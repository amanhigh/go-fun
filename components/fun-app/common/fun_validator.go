package common

// Custom Name Validator for alphanum and _,-
import (
	"regexp"

	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
)

// BUG: [MEDIUM] The documented underscore character is missing from the name pattern, rejecting supported student names and filters.
const NAME_REGEX = `^[0-9a-zA-Z- ]+$`

var nameMatcher = regexp.MustCompile(NAME_REGEX)
var matcherMap = map[string]*regexp.Regexp{
	"student": nameMatcher,
}

/*
	Validate Student Name

Checks if Name is AlphaNum.
Allowed Chars -,_
*/
func NameValidator(fl validator.FieldLevel) (check bool) {
	/* Extract Entity Name */
	entityName := fl.Param()

	// Finding Corresponding Matcher
	if matcher, ok := matcherMap[entityName]; ok {
		name := fl.Field().String()
		// Apply Regex
		check = matcher.MatchString(name)

		log.Debug().Str("Entity", entityName).Str("Name", name).Bool("Check", check).Msg("NameValidator Error")
	} else {
		log.Error().Str("MatcherName", entityName).Msg("NameValidator Error")
	}
	return
}
