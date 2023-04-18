package tags

import (
	"users_api/src/errorss"

	"gorm.io/gorm"
)

type tagsDBRepository struct {
	db *gorm.DB
}

func (t tagsDBRepository) findAll() []Tag {
	allTags := []Tag{}
	tx := t.db.Order("id").Find(&allTags)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error consultando Tags:" + tx.Error.Error()})
	}
	return allTags
}

func (t tagsDBRepository) save(toSave Tag) Tag {
	tx := t.db.Save(&toSave)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error guardando tag:" + tx.Error.Error()})
	}
	return toSave
}

func (t tagsDBRepository) delete(toDel Tag) Tag {
	tx := t.db.Delete(&toDel)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error eliminando tag:" + tx.Error.Error()})
	}
	return toDel
}
