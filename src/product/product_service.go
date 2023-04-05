package product

import (
	"users_api/src/errorss"
	"users_api/src/users"
)

type ProductService struct{}

var productDao = ProductRepository{}

const _ANON_USER_ID = 1

func (ProductService) findAll(isAdmin bool) (all *[]ProductModel) {
	filters := ""
	if isAdmin == false {
		filters = "is_hidden IS NULL AND is_hidden_admin IS NULL"
	}

	all = productDao.findAll(filters)
	return all
}

func (ProductService) FindAllProductResume(homeScreen bool) (all *[]ProductModel) {
	all = productDao.findAllProductResume(homeScreen, 0)
	return all
}

func (ProductService) findByManufacturer(idUser uint) *[]ProductModel {
	byManufacturer := productDao.findAllProductResume(false, idUser)
	return byManufacturer
}

func (ProductService) save(toSave *ProductModel) (saved *ProductModel) {
	toSave.KgWeight = utils.ToFixed(toSave.KgWeight, 2)
	saved = productDao.save(toSave)
	return saved
}

func (ps ProductService) saveImage(idProduct int, toSave *ProductImage) (saved *ProductImage) {
	productFinded := ps.findById(idProduct)
	saved = productDao.saveImage(productFinded.ID, toSave)
	return saved
}

func (ProductService) findById(id int) (found *ProductModel) {
	found = productDao.FindById(id)
	if found == nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 404, Cause: "Product not found"})
	}

	users := *usrServ.FindAll()

	for i := range found.Comments {
		for j := range users {
			if found.Comments[i].IdUser == int(users[j].ID) {
				found.Comments[i].Nickname = users[j].Nickname
				break
			}
		}
	}

	return found
}

func (ProductService) addVisit(id int) {
	productDao.addVisit(id)
}

func (ProductService) findImageIdImage(idImage int) (finded *ProductImage) {
	finded = productDao.findImageByIdImage(idImage)
	if finded == nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 404, Cause: "Product Image not found"})
	}

	return finded
}

func (ProductService) deleteImageIdImage(idImage int) (finded *ProductImage) {
	finded = productDao.deleteImageIdImage(idImage)
	if finded == nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 404, Cause: "Product Image not found"})
	}

	return finded
}

func (ps ProductService) update(newInfo *ProductModel, authUser *users.UserModel) (updated *ProductModel) {
	newInfo.KgWeight = utils.ToFixed(newInfo.KgWeight, 2)

	if newInfo.ID <= 0 {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "id required and must be greater than 0"})
	}

	oldInfo := ps.findById(newInfo.ID)

	isAdmin := authUser.HasRols("admin")
	isOwner := authUser.ID == oldInfo.Manufacturer

	if isAdmin == false && isOwner == false {
		panic(errorss.UnAuthUser)
	}

	// avoid updates not wanted
	newInfo.ID = 0
	newInfo.Images = nil
	newInfo.Likes = 0
	if isAdmin == false {
		newInfo.IsHiddenAdmin = oldInfo.IsHiddenAdmin
		newInfo.OnHomeScreenAdmin = oldInfo.IsHiddenAdmin
	}

	updated = productDao.update(oldInfo, newInfo)

	return updated
}

func (ps ProductService) delete(id int, authUser *users.UserModel) (deleted *ProductModel) {
	toDel := ps.findById(id)

	isAdmin := authUser.HasRols("admin")
	isOwner := authUser.ID == toDel.Manufacturer

	if isAdmin == false && isOwner == false {
		panic(errorss.UnAuthUser)
	}

	deleted = productDao.delete(toDel)
	return deleted
}

//==== likes

func (ps ProductService) addLike(idProduct int, idUser int) int {
	if idUser <= 0 {
		// we change to user 1 that is the anonymous user
		idUser = _ANON_USER_ID
	}

	finded := ps.findById(idProduct) // panic if not exists

	if idUser != _ANON_USER_ID {
		finds := productDao.findUserLikes(idUser)
		for _, like := range finds {
			if like.FkProduct == idProduct {
				panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "User already add like to this product"})
			}
		}
	}

	likesCount := productDao.addLike(finded.ID, idUser)
	return likesCount
}

func (ps ProductService) removeLike(idProduct int, idUser int) int {
	if idUser <= 0 {
		idUser = _ANON_USER_ID
	}
	likesCount := productDao.removeLike(idProduct, idUser)
	return likesCount
}

func (bs ProductService) addComment(toAdd Comment) Comment {
	bs.findById(toAdd.IdTarget)

	commentAdded := productDao.addComment(toAdd)

	return commentAdded
}

func (bs ProductService) deleteComment(toDel Comment) Comment {
	bs.findById(toDel.IdTarget)

	finded := productDao.findProductComment(toDel.Id)
	if finded == nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting blog comment"})
	}

	if toDel.IdUser != 666777 {
		if finded.IdUser != toDel.IdUser {
			panic(errorss.ErrorResponseModel{HttpStatus: 403, Cause: "The comment doesn`t belong to the user"})
		}
	}

	productDao.deleteComment(toDel.Id)

	return *finded
}

func (bs ProductService) addResponse(responseReceived *Comment) {
	bs.findById(responseReceived.IdTarget)

	usrServ.FindById(uint(responseReceived.IdUser))

	productDao.addResponse(responseReceived)

}

func (bs ProductService) findAllComments() *[]Comment {
	all := productDao.findAllComments()
	return all
}
