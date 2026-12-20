package groupsv2

import (
	"encoding/json/v2"
	"errors"
)

// UnmarshalJSON distinguishes a missing group_id from an explicit empty string.
func (r *CheckProductGroupRequestV2) UnmarshalJSON(data []byte) error {
	var in struct {
		GroupID *string `json:"group_id"`
	}
	if err := json.Unmarshal(data, &in, json.RejectUnknownMembers(true)); err != nil {
		return err
	}
	if in.GroupID == nil {
		return errors.New("group_id is required")
	}
	r.GroupID = *in.GroupID
	return nil
}
