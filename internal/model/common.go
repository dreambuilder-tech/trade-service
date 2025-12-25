package model

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type TableModel interface {
	TableName() string
}

func QueryList(ctx context.Context, table TableModel, db *gorm.DB, list any, where map[string]any) error {
	var (
		offset, limit int = -1, -1
		order         string
		ok            bool
		err           error
	)

	if _, ok = where["_offset"]; ok {
		offset, ok = where["_offset"].(int)
		if !ok {
			return errors.New("wrong condition _offset")
		}
		delete(where, "_offset")
	}
	if _, ok = where["_limit"]; ok {
		limit, ok = where["_limit"].(int)
		if !ok {
			return errors.New("wrong condition _limit")
		}
		delete(where, "_limit")
	}
	if _, ok = where["_order"]; ok {
		order, ok = where["_order"].(string)
		if !ok {
			return errors.New("wrong condition _order")
		}
		delete(where, "_order")
	}

	tx := db.WithContext(ctx).Table(table.TableName()).Where(where)
	if offset >= 0 {
		tx = tx.Offset(offset)
	}
	if limit >= 0 {
		tx = tx.Limit(limit)
	}
	if order != "" {
		tx = tx.Order(order)
	}
	err = tx.Find(&list).Error
	if err != nil {
		return err
	}

	return nil
}

func QueryListWithTotal(ctx context.Context, table TableModel, db *gorm.DB, list any, where map[string]any) (int64, error) {
	var (
		total         int64
		offset, limit int = -1, -1
		order         string
		in            map[string]any //column -> value...  处理特殊情况这个int不计入总数Count(&total)
		ok            bool
		err           error
	)

	if _, ok = where["_offset"]; ok {
		offset, ok = where["_offset"].(int)
		if !ok {
			return 0, errors.New("wrong condition _offset")
		}
		delete(where, "_offset")
	}
	if _, ok = where["_limit"]; ok {
		limit, ok = where["_limit"].(int)
		if !ok {
			return 0, errors.New("wrong condition _limit")
		}
		delete(where, "_limit")
	}
	if _, ok = where["_order"]; ok {
		order, ok = where["_order"].(string)
		if !ok {
			return 0, errors.New("wrong condition _order")
		}
		delete(where, "_order")
	}
	if _, ok = where["_in"]; ok {
		in, ok = where["_in"].(map[string]any)
		if !ok {
			return 0, errors.New("wrong condition _in")
		}
		delete(where, "_in")
	}

	tx := db.WithContext(ctx).Table(table.TableName()).Where(where)
	err = tx.Count(&total).Error
	if err != nil {
		return 0, err
	}

	if offset >= 0 {
		tx = tx.Offset(offset)
	}
	if limit >= 0 {
		tx = tx.Limit(limit)
	}
	if order != "" {
		tx = tx.Order(order)
	}
	if len(in) > 0 {
		tx = tx.Where(in)
	}
	err = tx.Find(&list).Error
	if err != nil {
		return 0, err
	}

	return total, nil
}
