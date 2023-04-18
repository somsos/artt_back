package tags

import (
	"users_api/src/helpers"
	"users_api/src/users"
)

var tagsRepo = tagsDBRepository{}
var tagsApi = tagsApiHandler{}

func LinkDependencies(dbHelperArg *helpers.DBHelper, apiHelperArg *helpers.ApiHelper, usrServ users.IUserService) {
	//external
	tagsRepo.db = dbHelperArg.DB
	tagsApi.apiHelper = apiHelperArg

	//internal
	tagsApi.repo = tagsRepo
	tagsApi.usrServ = usrServ

}
