package helpers

import (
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
