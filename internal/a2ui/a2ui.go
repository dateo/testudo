// Package a2ui is the agent side of A2UI v1.0 (https://a2ui.org, the
// schemas in spec/) for Testudo's assistant (docs/decisions/0034-ai-assistant.md,
// AI4 and AI5): the messages that build a surface in the browser, the
// dateo catalog of components the assistant may compose, and the
// validation every message passes before it is sent. The model never
// writes A2UI; the server builds it from the model's typed answer, and a
// message that fails validation is not sent.
package a2ui

import (
	"encoding/json"
	"fmt"
	"sort"
)

// Version is the protocol version every message carries.
const Version = "1.0"

// Component is one component of a surface: its ID, its type in the
// catalog and its properties.
type Component struct {
	ID    string
	Type  string
	Props map[string]any
}

// MarshalJSON writes the flat form the protocol uses:
// {"id": …, "component": …, <props>}.
func (c Component) MarshalJSON() ([]byte, error) {
	m := make(map[string]any, len(c.Props)+2)
	for k, v := range c.Props {
		m[k] = v
	}
	m["id"], m["component"] = c.ID, c.Type
	return json.Marshal(m)
}

// UnmarshalJSON reads the flat form.
func (c *Component) UnmarshalJSON(b []byte) error {
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	id, _ := m["id"].(string)
	typ, _ := m["component"].(string)
	delete(m, "id")
	delete(m, "component")
	*c = Component{ID: id, Type: typ, Props: m}
	return nil
}

// CreateSurface starts a surface, here always with its components.
type CreateSurface struct {
	SurfaceID  string         `json:"surfaceId"`
	CatalogID  string         `json:"catalogId"`
	Components []Component    `json:"components,omitempty"`
	DataModel  map[string]any `json:"dataModel,omitempty"`
}

// UpdateComponents adds or replaces components of a surface.
type UpdateComponents struct {
	SurfaceID  string      `json:"surfaceId"`
	Components []Component `json:"components"`
}

// UpdateDataModel sets a value in a surface's data model.
type UpdateDataModel struct {
	SurfaceID string `json:"surfaceId"`
	Path      string `json:"path,omitempty"`
	Value     any    `json:"value"`
}

// DeleteSurface removes a surface.
type DeleteSurface struct {
	SurfaceID string `json:"surfaceId"`
}

// Message is one agent-to-renderer message; exactly one part is set.
type Message struct {
	Version          string            `json:"version"`
	CreateSurface    *CreateSurface    `json:"createSurface,omitempty"`
	UpdateComponents *UpdateComponents `json:"updateComponents,omitempty"`
	UpdateDataModel  *UpdateDataModel  `json:"updateDataModel,omitempty"`
	DeleteSurface    *DeleteSurface    `json:"deleteSurface,omitempty"`
}

// Action is what the renderer sends back when a component's action
// fires: the event's name, the surface and component, and its context.
type Action struct {
	Name        string         `json:"name"`
	SurfaceID   string         `json:"surfaceId"`
	ComponentID string         `json:"sourceComponentId"`
	Context     map[string]any `json:"context,omitempty"`
}

// Surface builds the components of one surface.
type Surface struct {
	ID         string
	components []Component
	n          int
}

// NewSurface starts a surface.
func NewSurface(id string) *Surface { return &Surface{ID: id} }

// Add adds a component with a generated ID ("c1", "c2", …) and returns it.
func (s *Surface) Add(typ string, props map[string]any) string {
	s.n++
	id := fmt.Sprintf("c%d", s.n)
	s.components = append(s.components, Component{ID: id, Type: typ, Props: props})
	return id
}

// Root adds the root component.
func (s *Surface) Root(typ string, props map[string]any) {
	s.components = append(s.components, Component{ID: "root", Type: typ, Props: props})
}

// Create is the message that creates the surface with every component.
func (s *Surface) Create() Message {
	cs := append([]Component(nil), s.components...)
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].ID == "root" && cs[j].ID != "root" })
	return Message{Version: Version, CreateSurface: &CreateSurface{SurfaceID: s.ID, CatalogID: CatalogID, Components: cs}}
}
