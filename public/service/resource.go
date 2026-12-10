package service

import (
	"context"

	"github.com/warpstreamlabs/bento/internal/bundle"
	"github.com/warpstreamlabs/bento/internal/component/resource"
	"github.com/warpstreamlabs/bento/internal/docs"
	"github.com/warpstreamlabs/bento/internal/manager/mock"
)

// Resource is a plugin resource: a long-lived object, such as a connection or a
// client shared by several components, defined under the `resources` section
// of a config with a unique label. Other components of the same service find
// it by that label with (*Resources).AccessResource and type-assert it to the
// type the plugin constructed.
//
// Plugin resources are constructed before any other resource and closed after
// all of them. They are fixed at startup: they are not reloaded from resource
// files and are not managed through the streams API.
//
// Experimental: This type is experimental and therefore subject to change
// outside of major version releases.
type Resource interface {
	// Close releases the resource. It is called once, after every component
	// that may use the resource has shut down.
	Close(ctx context.Context) error
}

// ResourceConstructor is a func that's provided a configuration type and
// access to a service manager and must return an instantiation of a plugin
// resource based on the config, or an error.
type ResourceConstructor func(conf *ParsedConfig, mgr *Resources) (Resource, error)

// RegisterResource attempts to register a new plugin resource by providing a
// description of its configuration and a constructor for it. The constructor is
// called once for each entry of the `resources` section that names the plugin.
//
// Experimental: This function is experimental and therefore subject to change
// outside of major version releases.
func RegisterResource(name string, spec *ConfigSpec, ctor ResourceConstructor) error {
	return globalEnvironment.RegisterResource(name, spec, ctor)
}

// RegisterResource attempts to register a new plugin resource by providing a
// description of its configuration and a constructor for it. The constructor is
// called once for each entry of the `resources` section that names the plugin.
//
// Experimental: This method is experimental and therefore subject to change
// outside of major version releases.
func (e *Environment) RegisterResource(name string, spec *ConfigSpec, ctor ResourceConstructor) error {
	componentSpec := spec.component
	componentSpec.Name = name
	componentSpec.Type = docs.TypeResource
	return e.internal.ResourceAdd(func(conf resource.Config, nm bundle.NewManagement) (resource.V1, error) {
		pluginConf, err := extractConfig(nm, spec, name, conf.Plugin)
		if err != nil {
			return nil, err
		}
		return ctor(pluginConf, newResourcesFromManager(nm))
	}, componentSpec)
}

// WalkResources executes a provided function argument for every plugin
// resource that has been registered to the environment.
func (e *Environment) WalkResources(fn func(name string, config *ConfigView)) {
	for _, v := range e.internal.ResourceDocs() {
		fn(v.Name, &ConfigView{
			prov:      e.internal,
			component: v,
		})
	}
}

// AccessResource attempts to access a plugin resource by its label. The
// function is given the value the resource's constructor returned, which the
// caller type-asserts. During the call the resource is not closed or removed,
// but other components may use it in parallel. This action can block if the
// resource is being constructed or closed.
//
// Experimental: This method is experimental and therefore subject to change
// outside of major version releases.
func (r *Resources) AccessResource(ctx context.Context, name string, fn func(r Resource)) error {
	return r.mgr.AccessResource(ctx, name, func(v resource.V1) {
		fn(v)
	})
}

// HasResource confirms whether a plugin resource with a given label exists.
func (r *Resources) HasResource(name string) bool {
	return r.mgr.ProbeResource(name)
}

// MockResourcesOptAddResource instantiates the resources type with a plugin
// resource under the given label.
func MockResourcesOptAddResource(name string, res Resource) MockResourcesOptFn {
	return func(m *mock.Manager) {
		m.Resources[name] = res
	}
}
