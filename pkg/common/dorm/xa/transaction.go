package xa

import (
	"errors"

	"github.com/davycun/eta/pkg/common/dorm/es"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/logger"
	"gorm.io/gorm"
)

const (
	SyncEsData           = "xa_data_sync2es"
	GormInTransactionKey = "GormInTransactionKey"
)

type TxData struct {
	TargetData   any
	RollbackData any
	Delete       bool
	EsIndexName  string //es索引名字
}

func CommitOrRollback(txDb *gorm.DB, err error) {
	if !InTransaction(txDb) {
		return
	}
	if finishErr := Finish(txDb, err); finishErr != nil {
		logger.Errorf("DB Rollback Or Commit failed. %v", finishErr)
	}
}

// Finish 返回提交、回滚及补偿错误。调用方只有在回滚成功后才可考虑重试。
func Finish(txDb *gorm.DB, err error) error {
	var (
		err1   error
		txData *TxData
	)
	if !InTransaction(txDb) {
		return gorm.ErrInvalidTransaction
	}
	dt, b := txDb.Statement.Settings.LoadAndDelete(SyncEsData)
	if b {
		txData = dt.(*TxData)
	}
	if err != nil {
		err1 = txDb.Rollback().Error
		//注意下面的删除或者新增更新要反着操作，因为这里是rollback
		if txData != nil {
			if txData.Delete {
				err1 = errors.Join(err1, es.NewApi(global.GetES(), txData.EsIndexName).Upsert(txData.RollbackData))
			} else {
				err1 = errors.Join(err1, es.NewApi(global.GetES(), txData.EsIndexName).Delete(txData.RollbackData))
			}
		}
	} else {
		err1 = txDb.Commit().Error
	}
	return err1
}

func InTransaction(db *gorm.DB) bool {
	if db == nil {
		return false
	}
	_, b := db.Get(GormInTransactionKey)
	return b
}
func SetInTransaction(db *gorm.DB) {
	if db == nil {
		return
	}
	db1 := db.Set(GormInTransactionKey, true)
	CopyGormSetting(db1, db)
}

func Transaction(db *gorm.DB) *gorm.DB {
	if db == nil {
		return db
	}
	if InTransaction(db) {
		return db
	}
	tx := db.Begin()
	SetInTransaction(tx)
	return tx
}

func CopyGormSetting(src *gorm.DB, target *gorm.DB) {
	src.Statement.Settings.Range(func(key, value any) bool {
		target.Statement.Settings.Store(key, value)
		return true
	})
}
