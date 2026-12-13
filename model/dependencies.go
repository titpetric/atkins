package model

import (
	yaml "gopkg.in/yaml.v3"
)

// Dependencies represents job dependencies.
type Dependencies []string

// UnmarshalYAML reads depends_on as a string or a list of strings.
func (s *Dependencies) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*s = Dependencies([]string{node.Value})
		return nil
	}

	var deps []string
	if err := node.Decode(&deps); err != nil {
		return err
	}
	*s = Dependencies(deps)
	return nil
}
