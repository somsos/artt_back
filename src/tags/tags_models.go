package tags

import (
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Tag struct {
	Id        uint           `json:"id"`
	Name      string         `json:"name"`
	CreatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `json:"-"`
}

func (Tag) TableName() string {
	return "tags"
}

func (Tag) FromConcat(source string) []Tag {
	result := []Tag{}
	if source == "" {
		return result
	}
	rawTags := strings.Split(source, "|")
	for i := range rawTags {
		tagInfo := strings.Split(rawTags[i], ",")
		id, _ := strconv.Atoi(tagInfo[1])
		tagGot := Tag{Id: uint(id), Name: tagInfo[0]}
		result = append(result, tagGot)
	}
	return result
}

func (Tag) slicesEqual(a, b []Tag) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
