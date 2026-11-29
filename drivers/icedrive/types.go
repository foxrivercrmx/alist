package icedrive

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/alist-org/alist/v3/internal/model"
)

const (
	RootID     = "0"
	FolderUID  = "folder-"
	FileUID    = "file-"
	RootAPIURL = "https://apis.icedrive.net/v3/webapp"
)

type APIResponse struct {
	Error   bool   `json:"error"`
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

func (r APIResponse) Err() error {
	if !r.Error {
		return nil
	}
	if r.Message != "" {
		if r.Code != 0 {
			return fmt.Errorf("icedrive API error %d: %s", r.Code, r.Message)
		}
		return fmt.Errorf("icedrive API error: %s", r.Message)
	}
	if r.Code != 0 {
		return fmt.Errorf("icedrive API error code %d", r.Code)
	}
	return fmt.Errorf("icedrive API returned an error")
}

type CollectionResp struct {
	APIResponse
	ID      uint64 `json:"id,omitempty"`
	Access  string `json:"access,omitempty"`
	Results int    `json:"results,omitempty"`
	Data    []Item `json:"data,omitempty"`
}

type Item struct {
	ID        uint64 `json:"id"`
	UID       string `json:"uid,omitempty"`
	Filename  string `json:"filename"`
	ParentID  uint64 `json:"parentId,omitempty"`
	ModDate   int64  `json:"moddate,omitempty"`
	IsFolder  int    `json:"isFolder"`
	FileSize  uint64 `json:"filesize,omitempty"`
	Extension string `json:"extension,omitempty"`
	FileType  string `json:"fileType,omitempty"`
	Thumbnail string `json:"thumbnail,omitempty"`
}

func (i Item) Object(parentPath string) (model.Obj, error) {
	name := strings.TrimSpace(i.Filename)
	if name == "" {
		return nil, fmt.Errorf("icedrive returned an object without a filename")
	}
	id := strings.TrimSpace(i.UID)
	if id == "" {
		id = strconv.FormatUint(i.ID, 10)
	}
	if id == "" || id == "0" {
		return nil, fmt.Errorf("icedrive object %s has no id", name)
	}
	var modified time.Time
	if i.ModDate > 0 {
		modified = time.Unix(i.ModDate, 0)
	}
	return &model.Object{
		ID:       id,
		Name:     name,
		Path:     path.Join(parentPath, name),
		Size:     int64(i.FileSize),
		Modified: modified,
		IsFolder: i.IsFolder == 1,
	}, nil
}

type DownloadMultiResp struct {
	APIResponse
	URLs []DownloadURL `json:"urls,omitempty"`
}

type DownloadURL struct {
	ID       uint64 `json:"id"`
	Filename string `json:"filename,omitempty"`
	FileSize uint64 `json:"filesize,omitempty"`
	FolderID uint64 `json:"folderId,omitempty"`
	ModDate  int64  `json:"moddate,omitempty"`
	URL      string `json:"url,omitempty"`
}
