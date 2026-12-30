package virtax

import machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"

func ptr[T any](v T) *T { return &v }

// Named is a Described carrying only a name.
func Named(name string) *machinepb.Described {
	return &machinepb.Described{Name: ptr(name)}
}

// Describe builds the name, labels and tags a created thing carries.
// Empty parts are left unset.
func Describe(name string, labels map[string]string, tags []string) *machinepb.Described {
	d := &machinepb.Described{}
	if name != "" {
		d.Name = ptr(name)
	}
	if len(labels) > 0 {
		d.Labels = &machinepb.Labels{Labels: labels}
	}
	if len(tags) > 0 {
		d.Tags = &machinepb.Tags{Tags: tags}
	}
	return d
}

// Matching builds a list filter by name, labels and tags.
func Matching(name string, labels map[string]string, tags []string) *machinepb.Matching {
	m := &machinepb.Matching{Labels: labels, Tags: tags}
	if name != "" {
		m.Name = ptr(name)
	}
	return m
}
