package channel

import "math/rand"

func randomRoll() error {
	v := rand.Float64()
	switch {
	case v < 0.01:
		return ErrPermanentFailure
	case v < 0.11:
		return ErrTransientFailure
	default:
		return nil
	}
}
