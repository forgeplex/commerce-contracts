package catalogv1

import (
	"encoding/json/v2"
	"errors"
)

// UnmarshalJSON distinguishes a missing product_id from an explicit empty string.
func (r *GetListingRequest) UnmarshalJSON(data []byte) error {
	var in struct {
		ProductID *string `json:"product_id"`
	}
	if err := json.Unmarshal(data, &in, json.RejectUnknownMembers(true)); err != nil {
		return err
	}
	if in.ProductID == nil {
		return errors.New("product_id is required")
	}
	r.ProductID = *in.ProductID
	return nil
}
