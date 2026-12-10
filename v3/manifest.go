package v3

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"github.com/atomotic/iiif/internal/imageapi"
)

type Manifest struct {
	Context           string             `json:"@context"`
	ID                string             `json:"id"`
	Type              string             `json:"type"`
	Label             Label              `json:"label,omitempty"`
	Metadata          []Metadata         `json:"metadata,omitempty"`
	Summary           *Summary           `json:"summary,omitempty"`
	Thumbnail         []Thumbnail        `json:"thumbnail,omitempty"`
	ViewingDirection  string             `json:"viewingDirection,omitempty"`
	Behavior          []string           `json:"behavior,omitempty"`
	NavDate           string             `json:"navDate,omitempty"`
	Rights            string             `json:"rights,omitempty"`
	RequiredStatement *RequiredStatement `json:"requiredStatement,omitempty"`
	Provider          []Provider         `json:"provider,omitempty"`
	Homepage          []Homepage         `json:"homepage,omitempty"`
	Service           []Service          `json:"service,omitempty"`
	SeeAlso           []SeeAlso          `json:"seeAlso,omitempty"`
	Rendering         []Rendering        `json:"rendering,omitempty"`
	PartOf            []PartOf           `json:"partOf,omitempty"`
	Start             *Start             `json:"start,omitempty"`
	Services          []Services         `json:"services,omitempty"`
	Items             []Canvas           `json:"items,omitempty"`
	Structures        []Structure        `json:"structures,omitempty"`
	Annotations       []AnnotationPage   `json:"annotations,omitempty"`
}

func (m *Manifest) Serialize() string {
	iiif, _ := json.MarshalIndent(m, " ", " ")
	return string(iiif)
}

// NewItem adds a canvas to the manifest.
// If imageservice is provided and size is empty, dimensions are fetched from the image service via HTTP.
// If both imageservice and size are provided, the given size is used and no HTTP request is made.
func (m *Manifest) NewItem(canvasid string, label string, body string, size []int, imageservice string, thumb []int) error {
	var err error
	if imageservice != "" && len(size) == 0 {
		size, err = imageapi.GetSize(imageservice)
		if err != nil {
			return err
		}
	}

	var thumbURL string
	if imageservice != "" && len(thumb) == 2 {
		// thumbnail uses the same image format as the body (e.g. default.png for lossless tiles)
		ext := path.Ext(body)
		if ext == "" {
			ext = ".jpg"
		}
		thumbURL = fmt.Sprintf("%s/full/%d,%d/0/default%s", imageservice, thumb[0], thumb[1], ext)
	} else {
		thumbURL = body
	}

	c := Canvas{
		ID:    fmt.Sprintf("%s/canvas/%s", m.ID, canvasid),
		Type:  "Canvas",
		Width: size[0],
		Height: size[1],
		Label: Label{"none": {label}},
		Thumbnail: []Thumbnail{{
			ID:     thumbURL,
			Type:   "Image",
			Format: formatFromURL(thumbURL),
		}},
	}

	ap := AnnotationPage{
		ID:   fmt.Sprintf("%s/page/%s", m.ID, canvasid),
		Type: "AnnotationPage",
	}

	a := Annotation{
		ID:         fmt.Sprintf("%s/annotation/%s", m.ID, canvasid),
		Type:       "Annotation",
		Motivation: "painting",
		Target:     fmt.Sprintf("%s/canvas/%s", m.ID, canvasid),
	}

	b := Body{
		ID:     body,
		Type:   "Image",
		Format: formatFromURL(body),
		Width:  size[0],
		Height: size[1],
	}

	// Only add service if imageservice URL is provided
	if imageservice != "" {
		s := Service{
			ID:      imageservice,
			Type:    "ImageService3",
			Profile: "level0",
		}
		b.Service = append(b.Service, s)
	}

	a.Body = b
	ap.Items = append(ap.Items, a)
	c.Items = append(c.Items, ap)
	m.Items = append(m.Items, c)
	return nil
}

func NewManifest(id, base string) (*Manifest, error) {
	manifest := Manifest{
		Context: "http://iiif.io/api/presentation/3/context.json",
		Type:    "Manifest",
		ID:      fmt.Sprintf("%s/%s", base, id),
	}
	return &manifest, nil
}

// formatFromURL returns the media type of an image URL based on its extension,
// defaulting to image/jpeg.
func formatFromURL(u string) string {
	switch strings.ToLower(path.Ext(u)) {
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".tif", ".tiff":
		return "image/tiff"
	default:
		return "image/jpeg"
	}
}
