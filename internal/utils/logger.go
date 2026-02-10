package utils

import "go.uber.org/zap"

var Log *zap.Logger

func NewZapDevelopment() error {
	var err error
	Log, err = zap.NewDevelopment()
	if err != nil {
		return err
	}
	// Сброс буфера при завершении программы
	defer Log.Sync()
	return nil
}
