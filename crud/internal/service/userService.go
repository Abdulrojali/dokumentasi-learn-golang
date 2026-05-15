package userService

func Users(data string) string {
	return "hallo" + data
}

func DeleteUsers(id string) string {
	return "id anda :" + id
}

func CreateNewUser(user string, pass string) string {
	return "username :" + user + "password :" + pass
}
