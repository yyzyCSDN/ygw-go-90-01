package robot

import (
	"sort"

	"cobotsafe/internal/model"
)



func (c *Controller) Joint(name string) (model.Joint, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	joint := c.joints[name]
	if joint == nil {
		return model.Joint{}, false
	}
	return *joint, true
}

func (c *Controller) JointNames() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	names := make([]string, 0, len(c.joints))
	for name := range c.joints {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}



func (c *Controller) FaultyJoints(limit float64) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var names []string
	for name, joint := range c.joints {
		if joint.Enabled && joint.Torque > limit {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}
