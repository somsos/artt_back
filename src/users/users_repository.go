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
	findByRoles([]string) []UserModel
	saveImage(userImage *UserImage)
	findImage(idImage int) *UserImage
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

	if len(newInfo.Links) > 0 {
		links := newInfo.Links
		for i := range links {
			links[i].IdUser = int(oldUser.ID)
		}
		txDelLinks := dbHelper.DB.Where("id_user = ?", oldUser.ID).Delete(&[]Link{})
		if txDelLinks.Error != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error editing 1 user links"})
		}

		txLinks := dbHelper.DB.Create(&links)
		if txLinks.Error != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error editing 2 user links"})
		}
	}
	oldUser.Links = []Link{}
	newInfo.Links = []Link{}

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
	txD := dbHelper.DB.Delete(&UserModel{}, id)
	if txD.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting user: " + txD.Error.Error()})
	}
}

func (ur UserRepository) findByRoles(roles []string) []UserModel {
	foundUsers := []UserModel{}
	tx1 := dbHelper.DB.
		Preload(clause.Associations).
		Select("id", "email", "nickname", "phone", "street", "street_num", "description").
		Order("created_at").
		Find(&foundUsers)
	if tx1.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding users"})
	}

	makers := []UserModel{}
	for i := range foundUsers {
		if foundUsers[i].HasRols(roles...) {
			imageFound := UserImage{}
			dbHelper.DB.Where("id_user = ?", foundUsers[i].ID).Last(&imageFound)
			foundUsers[i].IdImage = imageFound.Id

			makers = append(makers, foundUsers[i])
		}
	}

	return makers
}

func (ur UserRepository) saveImage(userImage *UserImage) {
	txFindUser := dbHelper.DB.First(&UserModel{}).Where("id = ?", userImage.IdUser)
	if txFindUser.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding user to add image"})
	}

	txDeletePrevImages := dbHelper.DB.Where("id_user = ?", userImage.IdUser).Delete(&UserImage{})
	if txDeletePrevImages.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving image"})
	}

	txSave := dbHelper.DB.Save(&userImage)
	if txSave.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving image"})
	}

}

func (ur UserRepository) findImage(idImage int) *UserImage {
	found := UserImage{}
	txFindUser := dbHelper.DB.Where("id = ?", idImage).Last(&found)
	if txFindUser.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding user to add image"})
	}

	return &found
}
