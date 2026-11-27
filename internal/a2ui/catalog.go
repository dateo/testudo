package a2ui

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// CatalogID names the dateo catalog.
const CatalogID = "https://github.com/noahzmr/testudo/a2ui/catalogs/dateo/v1"

// Entry is one component of the dateo catalog: its props interface in
// docs/development/design-system/components/index.d.ts, the props that
// hold child IDs, and props the assistant may not set (callbacks).
type Entry struct {
	Name     string
	Props    string
	Children []string
	Omit     []string
	Doc      string
}

// Entries are the catalog's components (ADR 0034, AI4). The catalog file
// (dateo.json) is generated from them and index.d.ts: go generate.
var Entries = []Entry{
	{Name: "Stack", Props: "StackProps", Children: []string{"children"}, Doc: "Its children one under the other."},
	{Name: "Section", Props: "SectionProps", Children: []string{"children"}, Doc: "A titled group of children."},
	{Name: "Text", Props: "TextProps", Doc: "Text in a Markdown subset; [n] cites sources[n-1]. Links only to console routes (#/…) and concepts (docs:<id>)."},
	{Name: "Banner", Props: "BannerProps", Omit: []string{"actions"}, Doc: "A note: info for not sure, warning for not permitted, danger for an error."},
	{Name: "DiagnoseResult", Props: "DiagnoseResultProps", Doc: "The verdict of a check of one connection: pass or block, where it stops, the deciding rule, the stages."},
	{Name: "EvidenceList", Props: "EvidenceListProps", Doc: "The records an answer rests on: logged packets, anomalies, objects, each from a check of the turn."},
	{Name: "ChangeSetReview", Props: "ChangeSetReviewProps", Doc: "A proposal to review: sentence, objects and fields, impact, checked; Add to my draft is bound to its hash."},
	{Name: "NavigateButton", Props: "NavigateButtonProps", Doc: "A way to a console page: title, path (Area › Page › Object › Tab) and its address, a route #/… with a query of q, open, view, src and dst only."},
}

//go:generate go run ./gen

//go:embed dateo.json
var catalogJSON []byte

// Schema is the part of JSON Schema the dateo catalog uses.
type Schema struct {
	Type        string             `json:"type,omitempty"`
	Description string             `json:"description,omitempty"`
	Const       string             `json:"const,omitempty"`
	Ref         string             `json:"$ref,omitempty"`
	Enum        []string           `json:"enum,omitempty"`
	Properties  map[string]*Schema `json:"properties,omitempty"`
	Required    []string           `json:"required,omitempty"`
	Items       *Schema            `json:"items,omitempty"`
}

// ChildList is the protocol's type of a list of child IDs.
const ChildList = "common_types.json#/$defs/ChildList"

// Catalog is a catalog definition (catalog_definition.json).
type Catalog struct {
	Schema          string             `json:"$schema"`
	ID              string             `json:"$id"`
	ProtocolVersion string             `json:"protocolVersion"`
	Title           string             `json:"title"`
	Description     string             `json:"description"`
	CatalogID       string             `json:"catalogId"`
	Components      map[string]*Schema `json:"components"`
}

// Dateo is the dateo catalog as generated.
func Dateo() (*Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(catalogJSON, &c); err != nil {
		return nil, fmt.Errorf("dateo.json: %w", err)
	}
	return &c, nil
}

// CatalogJSON is the catalog file, for the renderer's capabilities.
func CatalogJSON() []byte { return catalogJSON }
