package helpers

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"users_api/src/errorss"
)

type Utils struct{}

func (*Utils) FromStringIdsToIntArray(source string, sep string) []int {
	result := []int{}
	arrayString := strings.Split(source, sep)
	for _, v := range arrayString {
		id, err1 := strconv.Atoi(v)
		if err1 != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error casting from string to number: " + err1.Error()})
		}
		result = append(result, id)
	}
	return result
}

func (*Utils) ToSlug(str string) string {
	str = strings.TrimSpace(str) // trim
	str = strings.ToLower(str)

	// remove accents, swap ñ for n, etc
	from := "àáäâèéëêìíïîòóöôùúüûñç·/_,:;"
	to := "aaaaeeeeiiiioooouuuunc------"

	for i := 0; i < len(to); i++ {
		fromC := from[i : i+1]
		toC := to[i : i+1]
		str = strings.ReplaceAll(str, fromC, toC)
	}

	str = regexp.MustCompile("[^a-z0-9 -]").ReplaceAllString(str, "")
	str = regexp.MustCompile("\\s+").ReplaceAllString(str, "-")
	str = regexp.MustCompile("-+").ReplaceAllString(str, "-")

	return str
}

func (*Utils) round(num float64) int {
	return int(num + math.Copysign(0.5, float64(num)))
}

func (u *Utils) ToFixed(numIn float32, precision int) float32 {
	num := float64(numIn)
	output := math.Pow(10, float64(precision))
	fixed := float64(u.round(num*output)) / output
	return float32(fixed)
}
