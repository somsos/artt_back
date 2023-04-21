package feedback

import (
	"users_api/src/errorss"

	"gorm.io/gorm"
)

type feedbackDAO struct {
	db *gorm.DB
}

func (t feedbackDAO) save(toSave feedback) feedback {
	tx := t.db.Save(&toSave)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error guardando feedback:" + tx.Error.Error()})
	}
	return toSave
}
