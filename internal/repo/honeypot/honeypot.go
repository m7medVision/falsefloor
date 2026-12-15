package honeypot

import entity "honeypot_golang/internal/entity/honeypot"

type Detector interface {
	Detect(input string) ([]entity.Match, error)
}
