package md5

import (
	"crypto/md5"
	"encoding/hex"
)

func Sum(data []byte) string {
	hash := md5.New()
	hash.Write(data)
	return hex.EncodeToString(hash.Sum(nil)) //返回三十二位的MD5值字节数组
}
