package encryptx

import (
	"crypto/md5"
	"fmt"
	"io"
)

func Md5Encrypt(str string) string {
	hash := md5.New()
	io.WriteString(hash, str)
	return fmt.Sprintf("%x", hash.Sum(nil))
}
