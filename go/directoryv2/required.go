package directoryv2

import (
	"encoding/json/v2"
	"errors"
)

// UnmarshalJSON distinguishes a missing subject from an explicit empty string.
func (r *LoginMerchantsRequestV2) UnmarshalJSON(data []byte) error {
	var in struct {
		Subject *string `json:"subject"`
	}
	if err := json.Unmarshal(data, &in, json.RejectUnknownMembers(true)); err != nil {
		return err
	}
	if in.Subject == nil {
		return errors.New("subject is required")
	}
	r.Subject = *in.Subject
	return nil
}

// UnmarshalJSON requires all three members before updating the request.
func (r *CheckMembershipRequestV2) UnmarshalJSON(data []byte) error {
	var in struct {
		Subject    *string `json:"subject"`
		MerchantID *string `json:"merchant_id"`
		Role       *string `json:"role"`
	}
	if err := json.Unmarshal(data, &in, json.RejectUnknownMembers(true)); err != nil {
		return err
	}
	if in.Subject == nil || in.MerchantID == nil || in.Role == nil {
		return errors.New("subject, merchant_id and role are required")
	}
	r.Subject, r.MerchantID, r.Role = *in.Subject, *in.MerchantID, *in.Role
	return nil
}
