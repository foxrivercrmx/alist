package icedrive

import (
	"context"
	"fmt"
	"strings"

	"github.com/alist-org/alist/v3/internal/driver"
	"github.com/alist-org/alist/v3/internal/errs"
	"github.com/alist-org/alist/v3/internal/model"
)

type Icedrive struct {
	model.Storage
	Addition
}

func (d *Icedrive) Config() driver.Config {
	return config
}

func (d *Icedrive) GetAddition() driver.Additional {
	return &d.Addition
}

func (d *Icedrive) Init(ctx context.Context) error {
	if strings.TrimSpace(d.Token) == "" {
		return fmt.Errorf("token is required")
	}
	if strings.TrimSpace(d.UserAgent) == "" {
		return fmt.Errorf("user_agent is required")
	}
	if _, err := d.rootFolderID(); err != nil {
		return err
	}
	return nil
}

func (d *Icedrive) Drop(ctx context.Context) error {
	return nil
}

func (d *Icedrive) GetRoot(ctx context.Context) (model.Obj, error) {
	rootID, err := d.rootFolderID()
	if err != nil {
		return nil, err
	}
	return &model.Object{
		ID:       rootID,
		Path:     "/",
		Name:     "root",
		IsFolder: true,
		Modified: d.GetStorage().Modified,
	}, nil
}

func (d *Icedrive) List(ctx context.Context, dir model.Obj, args model.ListArgs) ([]model.Obj, error) {
	folderID, err := d.rootFolderID()
	if err != nil {
		return nil, err
	}
	if dir != nil && dir.GetID() != "" {
		folderID, err = folderIDFromObjID(dir.GetID())
		if err != nil {
			return nil, err
		}
	}

	var resp CollectionResp
	httpResp, err := d.newRequest().
		SetContext(ctx).
		SetQueryParam("type", "cloud").
		SetQueryParam("folderId", folderID).
		SetResult(&resp).
		Get(RootAPIURL + "/collection")
	if err != nil {
		return nil, fmt.Errorf("failed to list icedrive folder %s: %w", folderID, err)
	}
	if err := checkHTTPResponse(httpResp); err != nil {
		return nil, err
	}
	if err := resp.Err(); err != nil {
		return nil, err
	}

	parentPath := "/"
	if dir != nil && dir.GetPath() != "" {
		parentPath = dir.GetPath()
	}
	objs := make([]model.Obj, 0, len(resp.Data))
	for _, item := range resp.Data {
		obj, err := item.Object(parentPath)
		if err != nil {
			return nil, err
		}
		objs = append(objs, obj)
	}
	return objs, nil
}

func (d *Icedrive) Link(ctx context.Context, file model.Obj, args model.LinkArgs) (*model.Link, error) {
	if file == nil {
		return nil, fmt.Errorf("file is nil")
	}
	fileID, err := fileIDFromObjID(file.GetID())
	if err != nil {
		return nil, err
	}

	var resp DownloadMultiResp
	httpResp, err := d.newRequest().
		SetContext(ctx).
		SetQueryParam("items", fileID).
		SetQueryParam("crypto", "false").
		SetResult(&resp).
		Get(RootAPIURL + "/download-multi")
	if err != nil {
		return nil, fmt.Errorf("failed to get icedrive download link: %w", err)
	}
	if err := checkHTTPResponse(httpResp); err != nil {
		return nil, err
	}
	if err := resp.Err(); err != nil {
		return nil, err
	}
	if len(resp.URLs) == 0 {
		return nil, fmt.Errorf("icedrive download-multi returned no urls")
	}
	url := strings.TrimSpace(resp.URLs[0].URL)
	if url == "" {
		return nil, fmt.Errorf("icedrive download-multi returned an empty url")
	}
	return &model.Link{URL: url}, nil
}

func (d *Icedrive) MakeDir(ctx context.Context, parentDir model.Obj, dirName string) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *Icedrive) Move(ctx context.Context, srcObj, dstDir model.Obj) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *Icedrive) Rename(ctx context.Context, srcObj model.Obj, newName string) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *Icedrive) Remove(ctx context.Context, obj model.Obj) error {
	return errs.NotImplement
}

func (d *Icedrive) Copy(ctx context.Context, srcObj, dstDir model.Obj) (model.Obj, error) {
	return nil, errs.NotImplement
}

func (d *Icedrive) Put(ctx context.Context, dstDir model.Obj, file model.FileStreamer, up driver.UpdateProgress) error {
	return errs.NotImplement
}
