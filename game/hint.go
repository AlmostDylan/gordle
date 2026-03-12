package game

import (
	"strings"
)

type hint byte

const (
	absentCharacter hint = iota
	wrongPosition
	correctPosition
)

func (h hint) String() string {
	switch h {
	case absentCharacter:
		return "#"
	case wrongPosition:
		return "x"
	case correctPosition:
		return "o"
	default:
		return "%" // shouldn't ever happen
	}
}

type feedback []hint

func (fb feedback) String() string {
	sb := strings.Builder{}
	for _, h := range fb {
		sb.WriteString(h.String())
	}

	return sb.String()
}

func (fb feedback) Equal(other feedback) bool {
	if len(fb) != len(other) {
		return false
	}

	for i, h := range fb {
		if h != other[i] {
			return false
		}
	}

	return true
}
