package sequence

// Sequence 序列接口, 用于生成序列号
type Sequence interface {
	Next() (uint64, error)
}
