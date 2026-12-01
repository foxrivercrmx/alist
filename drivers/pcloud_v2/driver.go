package pcloud_v2

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/alist-org/alist/v3/internal/driver"
	"github.com/alist-org/alist/v3/internal/errs"
	"github.com/alist-org/alist/v3/internal/model"
)

type PCloudV2 struct {
	model.Storage
	Addition
	apiHost string
}

func (d *PCloudV2) Config() driver.Config {
	return config
}

func (d *PCloudV2) GetAddition() driver.Additional {
	return &d.Addition
}

func (d *PCloudV2) Init(ctx context.Context) error {
	if strings.TrimSpace(d.AuthCode) == "" {
		return fmt.Errorf("auth_code is required")
	}
	if strings.TrimSpace(d.RootFolderID) == "" {
		d.RootFolderID = "0"
	}
	if numericID(d.RootFolderID) == "" {
		return fmt.Errorf("invalid root_folder_id %q", d.RootFolderID)
	}

	host, err := d.discoverAPIHost()
	if err != nil {
		return err
	}
	d.apiHost = host
	return nil
}

func (d *PCloudV2) Drop(ctx context.Context) error {
	return nil
}

func (d *PCloudV2) GetRoot(ctx context.Context) (model.Obj, error) {
	rootID := normalizeFolderID(d.RootFolderID)
	if rootID == "" {
		rootID = "d0"
	}
	return &model.Object{
		ID:       rootID,
		Path:     "/",
		Name:     "root",
		IsFolder: true,
		Modified: d.GetStorage().Modified,
	}, nil
}

func (d *PCloudV2) List(ctx context.Context, dir model.Obj, args model.ListArgs) ([]model.Obj, error) {
	folderID := d.RootFolderID
	if dir != nil && dir.GetID() != "" {
		folderID = dir.GetID()
	}
	numericFolderID := numericID(folderID)
	if numericFolderID == "" {
		return nil, fmt.Errorf("invalid folder id %q", folderID)
	}

	var resp ListFolderResp
	_, err := d.newRequest().
		SetContext(ctx).
		SetQueryParam("folderid", numericFolderID).
		SetQueryParam("recursive", "0").
		SetQueryParam("iconformat", "id").
		SetQueryParam("getkey", "1").
		SetQueryParam("getpublicfolderlink", "1").
		SetResult(&resp).
		Get(d.apiURL("/listfolder"))
	if err != nil {
		return nil, fmt.Errorf("failed to list pCloud folder %s: %w", folderID, err)
	}
	if err := resp.Err(); err != nil {
		return nil, err
	}
	if resp.Metadata == nil {
		return []model.Obj{}, nil
	}

	parentPath := ""
	if dir != nil {
		parentPath = dir.GetPath()
	}
	objs := make([]model.Obj, 0, len(resp.Metadata.Contents))
	for _, item := range resp.Metadata.Contents {
		obj, err := item.Object(parentPath)
		if err != nil {
			return nil, err
		}
		objs = append(objs, obj)
	}
	return objs, nil
}

func (d *PCloudV2) Link(ctx context.Context, file model.Obj, args model.LinkArgs) (*model.Link, error) {
	if file == nil {
		return nil, fmt.Errorf("file is nil")
	}
	fileID := numericID(file.GetID())
	if fileID == "" {
		return nil, fmt.Errorf("invalid file id %q", file.GetID())
	}

	// Jika DownProxyUrl (External Worker) diisi di UI AList, delegasikan /getfilelink ke Worker
	if strings.TrimSpace(d.DownProxyUrl) != "" {
		rawAPI := fmt.Sprintf(
			"%s?auth=%s&fileid=%s&forcedownload=1",
			d.apiURL("/getfilelink"),
			d.AuthCode,
			fileID,
		)
		return &model.Link{
			URL: rawAPI,
			Header: http.Header{
				"Accept":     []string{"application/json"},
				"Origin":     []string{pcloudOrigin},
				"Referer":    []string{pcloudReferer},
				"User-Agent": []string{d.userAgent()},
			},
		}, nil
	}

	// Jika DownProxyUrl kosong (Native Proxy /p/* atau akses lokal), eksekusi langsung di Go
	var resp GetFileLinkResp
	_, err := d.newRequest().
		SetContext(ctx).
		SetQueryParam("fileid", fileID).
		SetQueryParam("forcedownload", "1").
		SetResult(&resp).
		Get(d.apiURL("/getfilelink"))
	if err != nil {
		return nil, fmt.Errorf("failed to get pCloud download link: %w", err)
	}
	if err := resp.Err(); err != nil {
		return nil, err
	}
	if len(resp.Hosts) == 0 {
		return nil, fmt.Errorf("pCloud getfilelink returned no hosts")
	}
	host := strings.TrimSpace(resp.Hosts[0])
	if host == "" {
		return nil, fmt.Errorf("pCloud getfilelink returned an empty host")
	}
	path := resp.Path
	if path == "" {
		return nil, fmt.Errorf("pCloud getfilelink returned an empty path")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	return &model.Link{URL: "https://" + host + path}, nil
}

func (d *PCloudV2) MakeDir(ctx context.Context, parentDir model.Obj, dirName string) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *PCloudV2) Move(ctx context.Context, srcObj, dstDir model.Obj) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *PCloudV2) Rename(ctx context.Context, srcObj model.Obj, newName string) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *PCloudV2) Copy(ctx context.Context, srcObj, dstDir model.Obj) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *PCloudV2) Remove(ctx context.Context, obj model.Obj) error {
	return errs.NotImplement
}

func (d *PCloudV2) Put(ctx context.Context, dstDir model.Obj, file model.FileStreamer, up driver.UpdateProgress) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *PCloudV2) GetArchiveMeta(ctx context.Context, obj model.Obj, args model.ArchiveArgs) (model.ArchiveMeta, error) {
	return nil, errs.NotImplement
}

func (d *PCloudV2) ListArchive(ctx context.Context, obj model.Obj, args model.ArchiveInnerArgs) ([]model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *PCloudV2) Extract(ctx context.Context, obj model.Obj, args model.ArchiveInnerArgs) (*model.Link, error) {
	return nil, errs.NotImplement
}

func (d *PCloudV2) ArchiveDecompress(ctx context.Context, srcObj, dstDir model.Obj, args model.ArchiveDecompressArgs) ([]model.Obj, error) {
	return nil, errs.NotImplement
}

var (
	_ driver.Driver                  = (*PCloudV2)(nil)
	_ driver.GetRooter               = (*PCloudV2)(nil)
	_ driver.MkdirResult             = (*PCloudV2)(nil)
	_ driver.MoveResult              = (*PCloudV2)(nil)
	_ driver.RenameResult            = (*PCloudV2)(nil)
	_ driver.CopyResult              = (*PCloudV2)(nil)
	_ driver.Remove                  = (*PCloudV2)(nil)
	_ driver.PutResult               = (*PCloudV2)(nil)
	_ driver.ArchiveReader           = (*PCloudV2)(nil)
	_ driver.ArchiveDecompressResult = (*PCloudV2)(nil)
)
