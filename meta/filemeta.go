package meta

import (
	mydb "Golang_Pro/db"
)

// FileMeta ：文件元信息结构
type FileMeta struct {
	FileSha1 string // 文件哈希值
	FileName string // 文件名
	FileSize int64  // 文件大小
	Location string // 文件地址
	UploadAt string // 时间戳 --格式化后的字符串

}

var fileMetas map[string]FileMeta

func init() {
	fileMetas = make(map[string]FileMeta)
}

// UpdateFileMeta : 更新文件元信息
func UpdateFileMeta(fmeta FileMeta) {
	fileMetas[fmeta.FileSha1] = fmeta
}

// UpdataFileMetaDB:新增/更改文件元信息到mysql中
func UpdataFileMetaDB(fmeta FileMeta) bool {
	return mydb.OnFileUploadFinished(fmeta.FileSha1, fmeta.FileName, fmeta.FileSize, fmeta.Location)
}

// GetFileMeta : 通过 fileSha1 获取文件元对象
func GetFileMeta(fileSha1 string) FileMeta {
	return fileMetas[fileSha1]
}

// GetFileMetaDB ：从Mysql获取文件元信息
func GetFileMetaDB(fileSha1 string) (*FileMeta, error) {
	tfile, err := mydb.GetFileMeta(fileSha1)
	if err != nil {
		return nil, err
	}

	//将tbl_file 的结构转换为Filemeta
	fmeta := FileMeta{
		FileSha1: tfile.FileHash,
		FileName: tfile.FileNmae.String,
		FileSize: tfile.FileSize.Int64,
		Location: tfile.FileAddr.String,
	}
	return &fmeta, nil
}

// RemoveFileMeta : 删除信息
func RemoveFileMeta(fileSha1 string) {
	delete(fileMetas, fileSha1)
}
