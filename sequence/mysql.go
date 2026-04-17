package sequence

//
//import (
//	"database/sql"
//
//	"github.com/zeromicro/go-zero/core/logx"
//	"github.com/zeromicro/go-zero/core/stores/sqlx"
//)
//
//const sqlReplaceIntoStub = "REPLACE INTO sequence (stub) VALUES ('a')"
//
//type MySQL struct {
//	conn sqlx.SqlConn
//}
//
//func NewMySQL(c sqlx.SqlConn)Sequence {
//	return &MySQL{conn: c}
//}
//func (m *MySQL) Next() (seq uint64, err error) {
//	var stmt sqlx.StmtSession
//	stmt, err = m.conn.Prepare(sqlReplaceIntoStub)
//	if err != nil {
//		logx.Errorw("mysql prepare failed", logx.LogField{Key: "err", Value: err.Error()})
//		return 0, err
//	}
//	defer stmt.Close()
//
//	//执行
//	var rest sql.Result
//	rest, err = stmt.Exec()
//	if err != nil {
//		logx.Errorw("mysql exec failed", logx.LogField{Key: "err", Value: err.Error()})
//		return 0, err
//	}
//	var lid int64
//	lid, err = rest.LastInsertId()
//	if err != nil {
//		logx.Errorw("mysql last insert id failed", logx.LogField{Key: "err", Value: err.Error()})
//		return 0, err
//	}
//	seq = uint64(lid)
//	return
//}
