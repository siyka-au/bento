package bundle

import (
	"fmt"
	"sort"

	"github.com/warpstreamlabs/bento/internal/component"
	"github.com/warpstreamlabs/bento/internal/component/resource"
	"github.com/warpstreamlabs/bento/internal/docs"
)

// AllResources is a set containing every plugin resource that has been imported.
var AllResources = &ResourceSet{
	specs: map[string]resourceSpec{},
}

//------------------------------------------------------------------------------

// ResourceAdd adds a new resource to this environment by providing a
// constructor and documentation.
func (e *Environment) ResourceAdd(constructor ResourceConstructor, spec docs.ComponentSpec) error {
	return e.resources.Add(constructor, spec)
}

// ResourceInit attempts to initialise a resource from a config.
func (e *Environment) ResourceInit(conf resource.Config, mgr NewManagement) (resource.V1, error) {
	return e.resources.Init(conf, mgr)
}

// ResourceDocs returns a slice of resource specs, which document each method.
func (e *Environment) ResourceDocs() []docs.ComponentSpec {
	return e.resources.Docs()
}

//------------------------------------------------------------------------------

// ResourceConstructor constructs a resource component.
type ResourceConstructor func(resource.Config, NewManagement) (resource.V1, error)

type resourceSpec struct {
	constructor ResourceConstructor
	spec        docs.ComponentSpec
}

// ResourceSet contains an explicit set of resources available to a Bento service.
type ResourceSet struct {
	specs map[string]resourceSpec
}

// Add a new resource to this set by providing a spec (name, documentation, and
// constructor).
func (s *ResourceSet) Add(constructor ResourceConstructor, spec docs.ComponentSpec) error {
	if !nameRegexp.MatchString(spec.Name) {
		return fmt.Errorf("component name '%v' does not match the required regular expression /%v/", spec.Name, nameRegexpRaw)
	}
	if s.specs == nil {
		s.specs = map[string]resourceSpec{}
	}
	spec.Type = docs.TypeResource
	s.specs[spec.Name] = resourceSpec{
		constructor: constructor,
		spec:        spec,
	}
	return nil
}

// Init attempts to initialise a resource from a config.
func (s *ResourceSet) Init(conf resource.Config, mgr NewManagement) (resource.V1, error) {
	spec, exists := s.specs[conf.Type]
	if !exists {
		return nil, component.ErrInvalidType("resource", conf.Type)
	}
	c, err := spec.constructor(conf, mgr)
	err = wrapComponentErr(mgr, "resource", err)
	return c, err
}

// Docs returns a slice of resource specs, which document each method.
func (s *ResourceSet) Docs() []docs.ComponentSpec {
	var docs []docs.ComponentSpec
	for _, v := range s.specs {
		docs = append(docs, v.spec)
	}
	sort.Slice(docs, func(i, j int) bool {
		return docs[i].Name < docs[j].Name
	})
	return docs
}

// DocsFor returns the documentation for a given component name, returns a
// boolean indicating whether the component name exists.
func (s *ResourceSet) DocsFor(name string) (docs.ComponentSpec, bool) {
	c, ok := s.specs[name]
	if !ok {
		return docs.ComponentSpec{}, false
	}
	return c.spec, true
}
