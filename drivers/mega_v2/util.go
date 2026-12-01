package mega_v2

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"time"
	"unsafe"

	"github.com/t3rm1n4l/go-mega"
)

// getSessionID extracts the session ID from a mega.Mega client.
// Uses the public GetSessionID() method provided by the go-mega library.
// Returns an empty string if the client is nil or not logged in.
func getSessionID(m *mega.Mega) string {
	if m == nil {
		return ""
	}
	return m.GetSessionID()
}

// extractNodeMeta extracts the unexported key and iv from mega.Node using reflection.
// Returns:
//   - nodeID: The node hash (publicly accessible via GetHash())
//   - keyHex: 32-character hex string (16-byte AES-128 key)
//   - ivHex: 16-character hex string (8-byte nonce)
//
// The key and iv fields in mega.Node are unexported, so we use unsafe pointer
// arithmetic to access them from the embedded NodeMeta struct.
func extractNodeMeta(node *mega.Node) (nodeID, keyHex, ivHex string, err error) {
	if node == nil {
		err = fmt.Errorf("node is nil")
		return
	}

	// Get node ID (public method)
	nodeID = node.GetHash()

	// Check file type - folders don't have the same encryption structure
	if node.GetType() != mega.FILE {
		// For folders, we only return nodeID
		return
	}

	// Use reflection to access the unexported 'meta' field
	nodeValue := reflect.ValueOf(node).Elem()
	metaField := nodeValue.FieldByName("meta")

	if !metaField.IsValid() {
		err = fmt.Errorf("meta field not found in Node struct")
		return
	}

	// meta is a NodeMeta struct with unexported fields
	// NodeMeta struct layout:
	//   key     []byte  (offset 0)
	//   compkey []byte  (offset 24)
	//   iv      []byte  (offset 48)
	//   mac     []byte  (offset 72)

	metaPtr := unsafe.Pointer(metaField.UnsafeAddr())
	metaStruct := (*NodeMetaAccessor)(metaPtr)

	if len(metaStruct.Key) < 16 {
		err = fmt.Errorf("key too short or empty (len=%d)", len(metaStruct.Key))
		return
	}

	if len(metaStruct.Iv) < 8 {
		err = fmt.Errorf("iv too short or empty (len=%d)", len(metaStruct.Iv))
		return
	}

	// Extract 16-byte AES key
	keyHex = hex.EncodeToString(metaStruct.Key[:16])

	// Extract 8-byte nonce (will be expanded by Egress Node to 16-byte CTR IV)
	ivHex = hex.EncodeToString(metaStruct.Iv[:8])

	return
}

// NodeMetaAccessor mirrors the mega.NodeMeta struct layout
// to allow unsafe access to unexported fields.
// Based on github.com/t3rm1n4l/go-mega/mega.go:
//
//	type NodeMeta struct {
//		key     []byte
//		compkey []byte
//		iv      []byte
//		mac     []byte
//	}
type NodeMetaAccessor struct {
	Key     []byte
	Compkey []byte
	Iv      []byte
	Mac     []byte
}

// buildSignedURL constructs a signed redirect URL for the Smart Router / Egress Node.
//
// URL Format:
//
//	{routerURL}/stream?provider={providerTag}&nid={nodeID}&sid={sessionID}&key={keyHex}&iv={ivHex}&size={size}&name={encodedName}&exp={exp}&sig={sig}
//
// Canonical Payload Format for HMAC-SHA256 (used for signature):
//
//	{providerTag}:{nodeID}:{sessionID}:{keyHex}:{ivHex}:{size}:{exp}
//
// The session ID (sid) is required for MEGA API calls to fetch download URLs
// for private files. Without a valid sid, the API returns error -9 (Object not found)
// for non-public files.
//
// This canonical format must be synchronized with:
//   - Smart Router (asr) signature verification
//   - Egress Node (alist-proxy-node) signature verification
//
// The Egress Node will:
//  1. Verify HMAC-SHA256 signature
//  2. Check expiration timestamp
//  3. Call MEGA API (POST https://g.api.mega.co.nz/cs?sid=<sid>) to get CDN download URL ({"a":"g"})
//  4. Stream encrypted content and decrypt with AES-128-CTR using key + iv
func buildSignedURL(routerURL, providerTag, nodeID, sid, keyHex, ivHex string, size int64, fileName string, exp int64, hmacSecret string) string {
	// Clean trailing slash from router URL
	routerURL = strings.TrimRight(routerURL, "/")

	// Build canonical payload for HMAC signature
	// Format: {providerTag}:{nodeID}:{sid}:{keyHex}:{ivHex}:{size}:{exp}
	canonicalPayload := fmt.Sprintf("%s:%s:%s:%s:%s:%d:%d", providerTag, nodeID, sid, keyHex, ivHex, size, exp)

	// Generate HMAC-SHA256 signature (lowercase hex)
	mac := hmac.New(sha256.New, []byte(hmacSecret))
	mac.Write([]byte(canonicalPayload))
	sig := hex.EncodeToString(mac.Sum(nil))

	// URL-encode the file name
	encodedName := url.QueryEscape(fileName)

	// Build the final signed URL with sid parameter
	signedURL := fmt.Sprintf("%s/stream?provider=%s&nid=%s&sid=%s&key=%s&iv=%s&size=%d&name=%s&exp=%d&sig=%s",
		routerURL,
		url.QueryEscape(providerTag),
		url.QueryEscape(nodeID),
		url.QueryEscape(sid),
		url.QueryEscape(keyHex),
		url.QueryEscape(ivHex),
		size,
		encodedName,
		exp,
		sig,
	)

	return signedURL
}

// calculateExpiration calculates the expiration timestamp from TTL.
func calculateExpiration(ttl int) int64 {
	return time.Now().Unix() + int64(ttl)
}
