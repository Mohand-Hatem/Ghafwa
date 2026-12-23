// Package cloudinary stores image files in Cloudinary.
package cloudinary

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	sdk "github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

const (
	folder = "ghafwa"
	// Shrinks large pictures before they are stored; never enlarges.
	uploadTransformation = "c_limit,w_2000,h_2000,q_auto"
	// Sends each browser the best format it supports.
	deliveryTransformation = "f_auto,q_auto"
	timeout                = time.Minute
)

var errBadURL = errors.New("CLOUDINARY_URL must look like cloudinary://key:secret@cloud-name")

type Store struct {
	client *sdk.Cloudinary
}

// New reads a URL like cloudinary://key:secret@cloud-name.
func New(url string) (*Store, error) {
	// The library also accepts other schemes, such as https.
	if !strings.HasPrefix(url, "cloudinary://") {
		return nil, errBadURL
	}
	client, err := sdk.NewFromURL(url)
	if err != nil || client.Config.Cloud.CloudName == "" || client.Config.Cloud.APIKey == "" || client.Config.Cloud.APISecret == "" {
		// The library's error can repeat the URL, which holds the secret.
		return nil, errBadURL
	}
	return &Store{client: client}, nil
}

// Upload stores an image and returns the address to show it and its name for Delete.
func (s *Store) Upload(ctx context.Context, file io.Reader) (url, publicID string, err error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	result, err := s.client.Upload.Upload(ctx, file, uploader.UploadParams{
		Folder:         folder,
		ResourceType:   "image",
		AllowedFormats: api.CldAPIArray{"jpg", "png", "webp"},
		Transformation: uploadTransformation,
	})
	if err != nil {
		return "", "", fmt.Errorf("upload image: %w", err)
	}
	// Cloudinary reports refusals inside a successful call.
	if result.Error.Message != "" || result.SecureURL == "" {
		return "", "", fmt.Errorf("upload image: %q", result.Error.Message)
	}
	return deliveryURL(result.SecureURL), result.PublicID, nil
}

// Delete removes the file and the cached copies. A file that is already gone is not an error.
func (s *Store) Delete(ctx context.Context, publicID string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	invalidate := true
	result, err := s.client.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID: publicID, ResourceType: "image", Invalidate: &invalidate,
	})
	if err != nil {
		return fmt.Errorf("delete image %s: %w", publicID, err)
	}
	if result.Result != "ok" && result.Result != "not found" {
		return fmt.Errorf("delete image %s: %q %q", publicID, result.Result, result.Error.Message)
	}
	return nil
}

func deliveryURL(secureURL string) string {
	return strings.Replace(secureURL, "/upload/", "/upload/"+deliveryTransformation+"/", 1)
}
