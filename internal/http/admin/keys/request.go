package keys

type rotateRequest struct {
	Immediate bool `json:"immediate"`
	// RevokeOld deletes the old keys as well, so APIs stop trusting every
	// token they signed. It implies Immediate.
	RevokeOld bool `json:"revoke_old"`
}
