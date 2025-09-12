package nextspin

import "gotest/forward"

type Service struct{}

func (Service) Forward(url string) string { return "NEXTSPIN: " + "AAA" }
func (Service) Name() string              { return "NEXTSPIN" }

func init() {
	forward.Register("NEXTSPIN", Service{})
}
