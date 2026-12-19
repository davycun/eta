package setting_srv

import (
	"github.com/davycun/eta/pkg/common/caller"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/service/hook"
	"github.com/davycun/eta/pkg/core/ws"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/duke-git/lancet/v2/slice"
	jsoniter "github.com/json-iterator/go"
	"reflect"
)

func modifyCallback(cfg *hook.SrvConfig, pos hook.CallbackPosition) error {
	return caller.NewCaller().
		Call(func(cl *caller.Caller) error {
			return hook.AfterCreate(cfg, pos, func(cfg *hook.SrvConfig, newValues []reflect.Value) error {
				setting.HasCacheAll(cfg.TxDB, false)
				return nil
			})
		}).
		Call(func(cl *caller.Caller) error {
			return hook.AfterUpdate(cfg, pos, func(cfg *hook.SrvConfig, oldValues []reflect.Value, newValues []reflect.Value) error {
				setting.DelCache(cfg.TxDB, oldValues...)
				return nil
			})
		}).
		Call(func(cl *caller.Caller) error {
			return hook.AfterDelete(cfg, pos, func(cfg *hook.SrvConfig, oldValues []reflect.Value) error {
				setting.DelCache(cfg.TxDB, oldValues...)
				return nil
			})
		}).
		Call(func(cl *caller.Caller) error {
			return hook.AfterUpdate(cfg, pos, notifyConfigChanged)
		}).Err
}

func notifyConfigChanged(cfg *hook.SrvConfig, oldValues []reflect.Value, newValues []reflect.Value) error {
	notifyBody := slice.Map(newValues, func(_ int, v reflect.Value) setting.Setting {
		return setting.Setting{
			Namespace: entity.GetString(v, "namespace"),
			Category:  entity.GetString(v, "category"),
			Name:      entity.GetString(v, "name"),
		}
	})

	msg, err := jsoniter.MarshalToString(notifyBody)
	if err != nil {
		return err
	}
	ws.SendMessage(constants.WsKeySettingChanged, msg)
	return nil
}
