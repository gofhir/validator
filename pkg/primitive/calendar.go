package primitive

import (
	"strings"
	"time"

	"github.com/gofhir/validator/v2/internal/systemtype"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// A regex cannot tell how many days a month has, nor, in R5's, that a time needs a whole timezone:
// "Dates SHALL be valid dates", and with a time the timezone offset "SHALL be populated"
// (datatypes.html). Which types these rules bind is read from the FHIRPath system type of their
// value element.

// temporalKind is what the system type of a primitive's value asks of its text.
type temporalKind int

const (
	notTemporal      temporalKind = iota
	temporalDate                  // System.Date: a day has to exist
	temporalDateTime              // System.DateTime: that, and a timezone if and only if there is a time
)

// temporalKindOf reads the kind of a primitive type from its value element.
func temporalKindOf(value *registry.ElementDefinition) temporalKind {
	for _, t := range value.Type {
		switch t.Code {
		case systemtype.Prefix + "Date":
			return temporalDate
		case systemtype.Prefix + "DateTime":
			return temporalDateTime
		}
	}
	return notTemporal
}

// accepts reports whether value, a text the type's regex does not reject, is valid for its kind.
// Days are those of the proleptic Gregorian calendar, as in XML Schema's date types.
func (k temporalKind) accepts(value string) bool {
	switch k {
	case temporalDate:
		return dayExists(value)
	case temporalDateTime:
		if strings.IndexByte(value, 'T') < 0 {
			return isPartialDate(value) && dayExists(value)
		}
		return dayExists(value) && hasZone(value)
	default:
		return true
	}
}

// dayExists reports whether the day value starts with exists; a text too short to have a day does.
func dayExists(value string) bool {
	if len(value) < len(time.DateOnly) {
		return true
	}
	_, err := time.Parse(time.DateOnly, value[:len(time.DateOnly)])
	return err == nil
}

// isPartialDate reports whether value has the shape YYYY, YYYY-MM or YYYY-MM-DD.
func isPartialDate(value string) bool {
	if n := len(value); n != 4 && n != 7 && n != 10 {
		return false
	}
	for i := 0; i < len(value); i++ {
		if i == 4 || i == 7 {
			if value[i] != '-' {
				return false
			}
		} else if !isDigit(value[i]) {
			return false
		}
	}
	return true
}

// hasZone reports whether value ends in Z or in ±hh:mm.
func hasZone(value string) bool {
	if strings.HasSuffix(value, "Z") {
		return true
	}
	if len(value) < len("+00:00") {
		return false
	}
	z := value[len(value)-len("+00:00"):]
	return (z[0] == '+' || z[0] == '-') && isDigit(z[1]) && isDigit(z[2]) && z[3] == ':' && isDigit(z[4]) && isDigit(z[5])
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
