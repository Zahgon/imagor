package imagorpath

import (
	"regexp"
)

var pathRegex = regexp.MustCompile(
	"/*" +

		"(params/)?" +

		"((unsafe/)|([A-Za-z0-9-_=]{17,})/)?" +

		"(.+)?",
)

var paramsRegex = regexp.MustCompile(
	"/*" +

		"(meta/)?" +

		"(trim(:(top-left|bottom-right))?(:(\\d+))?/)?" +

		"(((0?\\.)?\\d+)x((0?\\.)?\\d+):(([0-1]?\\.)?\\d+)x(([0-1]?\\.)?\\d+)/)?" +

		"((adaptive-full-fit-in|adaptive-fit-in|full-fit-in|fit-in)/)?" +

		"(stretch/)?" +

		"((\\-?)(\\d*)x(\\-?)(\\d*)/)?" +

		"((\\d+)x(\\d+)(:(\\d+)x(\\d+))?/)?" +

		"((left|right|center)/)?" +

		"((top|bottom|middle)/)?" +

		"(smart/)?" +

		"(.+)?",
)

func Parse(path string) Params { _ = "STUB: not implemented"; return *new(Params) }

func Apply(p Params, path string) Params { _ = "STUB: not implemented"; return *new(Params) }

func SplitArgs(args string) []string { _ = "STUB: not implemented"; return nil }

func parseFilters(str string) (filters []Filter, path string) {
	_ = "STUB: not implemented"
	return nil, ""
}
