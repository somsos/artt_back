package users

import (
	"users_api/src/errorss"

	"github.com/jackc/pgconn"
	"gorm.io/gorm/clause"
)

type IUserRepository interface {
	saveUser(newUser *UserModel) *UserModel
	findAll() *[]UserModel
	findUserById(id uint) *UserModel
	updateUser(oldUser *UserModel, newInfo *UserModel) *UserModel
	deleteUser(id uint)
	findByEmail(email string) *UserModel
}

type UserRepository struct {
}

func (ur UserRepository) saveUser(newUser *UserModel) *UserModel {
	newUser.Rols = nil
	tx := dbHelper.DB.Create(&newUser)
	if tx.Error != nil {
		if pgErr, ok := tx.Error.(*pgconn.PgError); ok {
			if pgErr.ConstraintName == "user_email_unique" {
				panic(errorss.ErrorResponseModel{HttpStatus: 412, Cause: "Ese email ya existe, intente otro"})
			}
		}
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving user"})
	}
	return newUser
}

func (ur UserRepository) findAll() (allUsers *[]UserModel) {
	dbHelper.DB.Preload(clause.Associations).Find(&allUsers).Order("id")
	for i := range *allUsers {
		(*allUsers)[i].Password = ""
	}
	return allUsers
}

func (UserRepository) findUserById(id uint) *UserModel {
	var userFinded *UserModel
	dbHelper.DB.Preload(clause.Associations).Find(&userFinded, id)
	if userFinded.ID <= 0 {
		return nil
	}
	return userFinded
}

func (ur UserRepository) findByEmail(email string) (userFinded *UserModel) {

	tx := dbHelper.DB.Preload(clause.Associations).Where("Email = ?", email).Last(&userFinded)
	if tx.Error != nil {
		if tx.Error.Error() == "record not found" {
			panic(errorss.ErrorResponseModel{HttpStatus: 404, Cause: "Usuario o contraseña incorrectos"})
		}
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding user by email"})
	}

	if userFinded.ID == 0 || userFinded.Email == "" {
		return nil
	}
	return userFinded
}

func (ur UserRepository) updateUser(oldUser *UserModel, newInfo *UserModel) (userUpdated *UserModel) {

	newInfo.ID = 0

	//TODO: Agregar a notas, el como hacer actualizacion de una relacion muchos a muchos
	tx := dbHelper.DB.Model(&oldUser).Updates(&newInfo)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error editing user"})
	}

	if len(newInfo.Rols) > 0 {
		roles := newInfo.Rols
		err1 := dbHelper.DB.Model(&oldUser).Association("Rols").Replace(&roles)
		if err1 != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error editing user roles"})
		}
	}

	return oldUser
}

func (ur UserRepository) deleteUser(id uint) {
	dbHelper.DB.Delete(&UserModel{}, id)
}
