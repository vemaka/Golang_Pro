package db

import (
	mydb "Golang_Pro/db/mysql"
	"database/sql"
	"fmt"
)

// OnFileUploadFinished : 文件上传完成
func OnFileUploadFinished(filehash string, filename string,
	filesize int64, fileaddr string) bool {
	//通过 Prepared Statement 预输入
	stmt, err := mydb.DBConn().Prepare(
		"insert ignore into tbl_file(`file_sha1`,`file_name`,`file_size`," +
			"`file_addr`,`status`)values(?,?,?,?,1)")
	if err != nil {
		fmt.Println("Failed to prepara statement ,err :" + err.Error())
		return false
	}

	defer stmt.Close()

	// 插入SQL
	ret, err := stmt.Exec(filehash, filename, filesize, fileaddr)
	if err != nil {
		fmt.Println(err.Error())
		return false
	}

	//判断是否重复插入
	if rf, err := ret.RowsAffected(); nil == err {
		if rf <= 0 {
			//虽然插入成功，但没有产生新的表的记录
			fmt.Printf("File with hash:%s has been uploaded before", filehash)
		}
		return true
	}
	return false
}

type TableFile struct {
	FileHash string
	FileNmae sql.NullString
	FileSize sql.NullInt64
	FileAddr sql.NullString
}

// GetFileMeta:从mysql获取文件元信息
func GetFileMeta(filehash string) (*TableFile, error) {

	stmt, err := mydb.DBConn().Prepare(
		"select file_sha1,file_addr,file_name,file_size from tbl_file where file_sha1=? and status=1 limit 1")
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	defer stmt.Close()

	tfile := TableFile{}
	err = stmt.QueryRow(filehash).Scan(&tfile.FileHash, &tfile.FileAddr, &tfile.FileNmae, &tfile.FileSize)
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}
	return &tfile, nil

}
