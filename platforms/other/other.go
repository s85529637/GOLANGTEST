package other

import "gotest/forward"

type Service struct{}

func (Service) Forward(url string) string { return "OTHER: " + url }
func (Service) Name() string              { return "OTHER" }

func init() {
	forward.Register("OTHER", Service{})
}
