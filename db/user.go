package db

import (
	mydb "Golang_Pro/db/mysql"
	"fmt"
)

// UserSignup : 通过用户名及密码完成user表的注册操作
func UserSignUp(username string, passwd string) bool {
	// 先检查用户名是否存在
	var count int
	err := mydb.DBConn().QueryRow("SELECT COUNT(*) FROM tbl_user WHERE user_name = ?", username).Scan(&count)
	if err != nil {
		fmt.Println("Failed to check username existence:", err)
		return false
	}
	if count > 0 {
		fmt.Println("Username already exists")
		return false
	}

	// 如果用户名不存在，则执行插入操作
	stmt, err := mydb.DBConn().Prepare("INSERT INTO tbl_user (user_name, user_pwd) VALUES (?, ?)")
	if err != nil {
		fmt.Println("Failed to check username existence:", err)
		return false
	}
	// 后续代码保持不变

	defer stmt.Close()

	ret, err := stmt.Exec(username, passwd)
	if err != nil {
		fmt.Println("Failed to insert, err4:" + err.Error())
		return false
	}

	//判断是否有新的记录插入到数据库中，如果大于0，表示有新数据插入返回true,否则返回false
	rowsAffected, err := ret.RowsAffected()
	if err != nil {
		fmt.Printf("Failed to get rows affected: %v\n", err)
		return false // 或者根据你的逻辑返回适当的值
	}
	if rowsAffected > 0 {
		return true
	} else {
		return false
	}
}

// UserSignin : 判断密码是否正确
func UserSignin(username string, encpwd string) bool {

	stmt, err := mydb.DBConn().Prepare("select * from tbl_user where user_name=? limit 1")
	if err != nil {
		fmt.Println(err.Error())
		return false
	}

	rows, err := stmt.Query(username)
	if err != nil {
		fmt.Println(err.Error())
		return false
	} else if rows == nil {
		fmt.Println("User name not found:" + username)
		return false
	}

	pRows := mydb.ParseRows(rows)
	if len(pRows) > 0 && string(pRows[0]["user_pwd"].([]byte)) == encpwd {
		return true
	}
	return false
}

// UpdateToken: 刷新用户登录的token
func UpdateToken(username string, token string) bool {
	stmt, err := mydb.DBConn().Prepare(
		"replace into tbl_user_token(`user_name`,`user_token`)value(?,?)")
	if err != nil {
		fmt.Println(err.Error())
		return false
	}

	defer stmt.Close()

	_, err = stmt.Exec(username, token)
	if err != nil {
		fmt.Println(err.Error())
		return false
	}
	return true
}

type User struct {
	Username     string
	Emaile       string
	Phone        string
	SignupAt     string
	LastActiveAT string
	Status       int
}

func GetUserInfo(username string) (User, error) {
	user := User{}

	stmt, err := mydb.DBConn().Prepare("select user_name,signup_at from tbl_user where user_name=? limit 1")
	if err != nil {
		fmt.Print(err.Error())
		return user, err
	}

	defer stmt.Close()

	//执行查询操作
	err = stmt.QueryRow(username).Scan(&user.Username, &user.SignupAt)
	if err != nil {
		return user, err
	}

	return user, nil
}
