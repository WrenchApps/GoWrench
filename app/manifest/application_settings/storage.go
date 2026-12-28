package application_settings

import "wrench/app/manifest/validation"

func (c *ApplicationSettings) StorageReferences() validation.ValidateResult {
	var r validation.ValidateResult
	ids := map[string]int{}
	for _, a := range c.Actions {
		if a != nil {
			ids[a.Id]++
		}
	}
	for _, a := range c.Actions {
		if a == nil || a.ObjectStorage == nil {
			continue
		}
		o := a.ObjectStorage
		prefix := "actions[" + a.Id + "].objectStorage."
		if ids[a.Id] > 1 {
			r.AddError(prefix + "action id duplicated")
		}
		conn := c.Connections.StorageByID(o.ConnectionID)
		if conn == nil {
			r.AddError(prefix + "connectionId not found: " + o.ConnectionID)
		} else if o.Provider != "" && o.Provider != conn.Provider {
			r.AddError(prefix + "provider " + o.Provider + " is incompatible with connection " + conn.ID + " (" + conn.Provider + ")")
		}
	}
	return r
}
