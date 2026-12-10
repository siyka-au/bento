// Package resource is the component type of plugin resources: a labelled,
// long-lived object defined in the resources section of a config, which other
// components of the same manager find by label. Bento constructs them before
// any other resource and closes them after all of them.
package resource

import "context"

// V1 is a plugin resource as the manager holds it.
type V1 interface {
	// Close releases the resource. It is called once, after every component
	// that may use it has shut down.
	Close(ctx context.Context) error
}
