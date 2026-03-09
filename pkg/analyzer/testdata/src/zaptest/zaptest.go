package zaptest

import "go.uber.org/zap"

func example() {
	logger := zap.NewNop()
	sugar := logger.Sugar()

	// правило 1: начало с маленькой буквы
	logger.Info("starting server")    // корректно
	logger.Info("Starting server")    // want "log message should start with a lowercase letter"
	logger.Error("Failed to connect") // want "log message should start with a lowercase letter"

	// правило 2: только английский язык
	logger.Info("server is running")                                                                // корректно
	logger.Error("\u043e\u0448\u0438\u0431\u043a\u0430 \u0441\u0435\u0440\u0432\u0435\u0440\u0430") // want "log message should contain only English letters and spaces"

	// правило 3: спецсимволы
	logger.Info("server started") // корректно
	logger.Warn("warning!")       // want "log message should not contain special characters: !"
	logger.Error("failed!!!")     // want "log message should not contain special characters: !"

	// правило 4: чувствительные данные
	logger.Info("user authenticated")   // корректно
	logger.Info("user password secret") // want `log message may contain sensitive data`
	logger.Debug("token abc")           // want `log message may contain sensitive data`

	// правило 4: чувствительные данные через конкатенацию с переменными
	password := "secret"
	logger.Info("creds " + password) // want `log message concatenates potentially sensitive variable`

	// тесты sugaredlogger
	sugar.Infof("starting server")    // корректно
	sugar.Infof("Starting server")    // want "log message should start with a lowercase letter"
	sugar.Warnw("password leaked")    // want `log message may contain sensitive data`
	sugar.Debugw("request completed") // корректно

	// корректные лог-сообщения
	logger.Info("request completed", zap.String("method", "GET"))
	logger.Debug("cache hit")
	sugar.Infow("batch processed")
}
