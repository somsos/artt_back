package users

import (
	"fmt"
	"strings"
	"users_api/src/errorss"
	"users_api/src/helpers"
)

type IUserService interface {
	findAll() *[]UserModel
	findAllAllowedMakers() *[]UserModel
	save(newUser UserModel) *UserModel
	FindById(id uint) *UserModel
	update(newInfo *UserModel) *UserModel
	delete(id uint) *UserModel
	activate(id uint, code string) *errorss.ErrorResponseModel
	login(toLoggin *UserModel) (token string, user *UserModel)
	CheckRol(rolToSearch []string, token *helpers.TokenModel) bool
	saveImage(*UserImage)
	findImage(idImage int) *UserImage
}

type UserService struct {
}

var userRepo IUserRepository = UserRepository{}

var badCredentials = errorss.ErrorResponseModel{HttpStatus: 400, Cause: "Usuario o contraseña incorrectos"}
var userNotFound = errorss.ErrorResponseModel{HttpStatus: 404, Cause: "Usuario no encontrado"}

func (UserService) findAll() *[]UserModel {
	return userRepo.findAll()
}

func (UserService) save(newUser UserModel) *UserModel {

	//plain, hash := crypto.GenerateRandomHash()
	//Logger.LogF(true, "Activation code:", plain)
	//newUser.ActivationHash = hash

	passHash := helpers.GetHash(newUser.Password)
	newUser.Password = passHash

	return userRepo.saveUser(&newUser)
}

func (UserService) FindById(id uint) *UserModel {
	userFinded := userRepo.findUserById(id)
	if userFinded == nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 404, Cause: "User not found"})
	}
	return userFinded
}

func (uServ UserService) update(newInfo *UserModel) *UserModel {
	oldUser := uServ.FindById(newInfo.ID)
	if oldUser == nil {
		panic(userNotFound)
	}

	return userRepo.updateUser(oldUser, newInfo)
}

func (uServ UserService) delete(id uint) *UserModel {
	toDel := uServ.FindById(id)
	if toDel == nil {
		panic(userNotFound)
	}

	userRepo.deleteUser(toDel.ID)

	return toDel
}

func (uServ UserService) activate(id uint, code string) *errorss.ErrorResponseModel {
	userFinded := uServ.FindById(id)
	if userFinded == nil {
		return &badCredentials
	}

	if uServ.isUserActiivated(userFinded) {
		return &errorss.ErrorResponseModel{HttpStatus: 400, Cause: "User already activated"}
	}

	isMatch := helpers.PasswordMatches(userFinded.ActivationHash, code)
	if isMatch {
		userRepo.updateUser(userFinded, &UserModel{ActivationHash: "_"})
		return nil
	} else {
		return &badCredentials
	}

}

func (uServ UserService) login(toLoggin *UserModel) (token string, user *UserModel) {
	userFinded := userRepo.findByEmail(toLoggin.Email)
	if userFinded == nil {
		panic(badCredentials)
	}

	// if !uServ.isUserActiivated(userFinded) {
	//	 panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "Email validation requied"})
	// }

	isMatch := helpers.PasswordMatches(userFinded.Password, toLoggin.Password)
	if !isMatch {
		panic(badCredentials)
	}

	token = helpers.GenerateToken(fmt.Sprint(userFinded.ID))

	return token, userFinded
}

func (uServ UserService) isUserActiivated(u *UserModel) bool {
	return u.ActivationHash == "_" || u.ActivationHash == ""
}

func (uServ UserService) CheckRol(rolToSearch []string, token *helpers.TokenModel) bool {
	if token.IdUser <= 0 {
		return false
	}

	userLogged := usrServ.FindById(token.IdUser)

	return userLogged.HasRols(rolToSearch...)
}

func (uServ UserService) findAllAllowedMakers() *[]UserModel {
	makers := userRepo.findByRoles([]string{"admin", "products"})
	return &makers
}

func (uServ UserService) saveImage(userImage *UserImage) {
	userRepo.saveImage(userImage)
}

func (uServ UserService) findImage(idImage int) *UserImage {
	found := userRepo.findImage(idImage)
	startCut := strings.Index(found.Base64, ",") + 1
	found.Base64 = found.Base64[startCut:]
	return found
}
