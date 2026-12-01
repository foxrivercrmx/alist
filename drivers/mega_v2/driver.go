package mega_v2

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/alist-org/alist/v3/internal/driver"
	"github.com/alist-org/alist/v3/internal/errs"
	"github.com/alist-org/alist/v3/internal/model"
	"github.com/pquerna/otp/totp"
	log "github.com/sirupsen/logrus"
	"github.com/t3rm1n4l/go-mega"
)

// MegaV2 is a Control Plane driver for MEGA.
// It only handles listing folders and generating signed redirect URLs.
// Actual file download and decryption is delegated to external Egress Nodes.
type MegaV2 struct {
	model.Storage
	Addition

	// MEGA session
	client *mega.Mega

	// Mutex to protect session (prevent concurrent login attempts)
	mu sync.RWMutex
}

// Config returns the driver configuration
func (d *MegaV2) Config() driver.Config {
	return config
}

// GetAddition returns the additional configuration
func (d *MegaV2) GetAddition() driver.Additional {
	return &d.Addition
}

// Init initializes the MEGA session
func (d *MegaV2) Init(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Create new MEGA client
	d.client = mega.New()

	// Handle 2FA
	var twoFACode = d.TwoFACode
	if d.TwoFASecret != "" {
		code, err := totp.GenerateCode(d.TwoFASecret, time.Now())
		if err != nil {
			return fmt.Errorf("generate totp code failed: %w", err)
		}
		twoFACode = code
	}

	// Login to MEGA
	err := d.client.MultiFactorLogin(d.Email, d.Password, twoFACode)
	if err != nil {
		return fmt.Errorf("mega login failed: %w", err)
	}

	log.Debugf("MegaV2: Successfully logged in as %s", d.Email)
	return nil
}

// Drop cleans up the MEGA session
func (d *MegaV2) Drop(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// MEGA client doesn't have explicit logout
	d.client = nil
	return nil
}

// GetRoot returns the root folder node
func (d *MegaV2) GetRoot(ctx context.Context) (model.Obj, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var rootNode *mega.Node
	if d.RootFolderID != "" {
		// Use custom root folder
		rootNode = d.client.FS.HashLookup(d.RootFolderID)
		if rootNode == nil {
			return nil, fmt.Errorf("root folder not found: %s", d.RootFolderID)
		}
	} else {
		// Use default Cloud Drive root
		rootNode = d.client.FS.GetRoot()
	}

	// Root doesn't need encryption metadata
	return NewMegaV2Object(rootNode, "", ""), nil
}

// List returns the contents of a folder
func (d *MegaV2) List(ctx context.Context, dir model.Obj, args model.ListArgs) ([]model.Obj, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	megaObj, ok := dir.(*MegaV2Object)
	if !ok {
		log.Errorf("MegaV2 List: cannot convert dir to MegaV2Object: %+v", dir)
		return nil, fmt.Errorf("invalid directory object type")
	}

	// Get children nodes
	nodes, err := d.client.FS.GetChildren(megaObj.node)
	if err != nil {
		return nil, fmt.Errorf("failed to get children: %w", err)
	}

	// Use map to deduplicate by name (MEGA allows same-named files)
	// Take the most recent if duplicate exists
	objMap := make(map[string]*MegaV2Object)

	for _, node := range nodes {
		ntype := node.GetType()
		if ntype != mega.FILE && ntype != mega.FOLDER {
			continue
		}

		// For files, extract encryption metadata
		var keyHex, ivHex string
		if ntype == mega.FILE {
			_, keyHex, ivHex, err = extractNodeMeta(node)
			if err != nil {
				log.Warnf("MegaV2 List: failed to extract meta for %s: %v", node.GetName(), err)
				continue // Skip files we can't decrypt
			}
		}

		obj := NewMegaV2Object(node, keyHex, ivHex)

		// Deduplicate by name, keep newest
		if existing, found := objMap[node.GetName()]; found {
			if obj.ModTime().After(existing.ModTime()) {
				objMap[node.GetName()] = obj
			}
		} else {
			objMap[node.GetName()] = obj
		}
	}

	// Convert map to slice
	result := make([]model.Obj, 0, len(objMap))
	for _, obj := range objMap {
		result = append(result, obj)
	}

	return result, nil
}

// Link generates a signed redirect URL for file download.
// This driver does NOT perform actual download - it only generates
// a signed URL that the Smart Router / Egress Node will use.
func (d *MegaV2) Link(ctx context.Context, file model.Obj, args model.LinkArgs) (*model.Link, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	megaObj, ok := file.(*MegaV2Object)
	if !ok {
		return nil, fmt.Errorf("invalid file object type")
	}

	// Verify this is a file, not a folder
	if megaObj.IsDir() {
		return nil, fmt.Errorf("cannot generate link for directory")
	}

	// Verify we have encryption metadata
	if megaObj.keyHex == "" || megaObj.ivHex == "" {
		return nil, fmt.Errorf("missing encryption metadata for file")
	}

	// Extract session ID from active MEGA client
	// This is required for the Egress Node to call MEGA API for private files
	sid := getSessionID(d.client)
	if sid == "" {
		return nil, fmt.Errorf("MEGA session ID is empty - not logged in or session expired")
	}

	// Calculate expiration
	exp := calculateExpiration(d.TokenTTL)

	// Build signed redirect URL with session ID
	signedURL := buildSignedURL(
		d.RouterURL,
		d.ProviderTag,
		megaObj.nodeID,
		sid,
		megaObj.keyHex,
		megaObj.ivHex,
		megaObj.GetSize(),
		megaObj.GetName(),
		exp,
		d.HMACSecret,
	)

	// Return URL-only link (no data streaming from AList)
	// AList will issue HTTP 302 redirect to the Smart Router
	return &model.Link{
		URL: signedURL,
	}, nil
}

// ============================================================
// Write operations - Return NotSupport (Control Plane mode)
// ============================================================

func (d *MegaV2) MakeDir(ctx context.Context, parentDir model.Obj, dirName string) error {
	return errs.NotSupport
}

func (d *MegaV2) Move(ctx context.Context, srcObj, dstDir model.Obj) error {
	return errs.NotSupport
}

func (d *MegaV2) Rename(ctx context.Context, srcObj model.Obj, newName string) error {
	return errs.NotSupport
}

func (d *MegaV2) Copy(ctx context.Context, srcObj, dstDir model.Obj) error {
	return errs.NotSupport
}

func (d *MegaV2) Remove(ctx context.Context, obj model.Obj) error {
	return errs.NotSupport
}

func (d *MegaV2) Put(ctx context.Context, dstDir model.Obj, stream model.FileStreamer, up driver.UpdateProgress) error {
	return errs.NotSupport
}

// Ensure MegaV2 implements driver.Driver
var _ driver.Driver = (*MegaV2)(nil)
