package slogtest

import "log/slog"

func example() {
	// правило 1: начало с маленькой буквы
	slog.Info("starting server")    // корректно
	slog.Info("Starting server")    // want "log message should start with a lowercase letter"
	slog.Error("failed to connect") // корректно
	slog.Error("Failed to connect") // want "log message should start with a lowercase letter"

	// правило 2: только английский язык
	slog.Info("starting server")                                                                                          // корректно
	slog.Info("\u0437\u0430\u043f\u0443\u0441\u043a \u0441\u0435\u0440\u0432\u0435\u0440\u0430")                          // want "log message should contain only English letters and spaces"
	slog.Error("\u043e\u0448\u0438\u0431\u043a\u0430 \u043f\u043e\u0434\u043a\u043b\u044e\u0447\u0435\u043d\u0438\u044f") // want "log message should contain only English letters and spaces"

	// правило 3: спецсимволы и эмодзи
	slog.Info("server started")          // корректно
	slog.Info("server started!")         // want "log message should not contain special characters: !"
	slog.Error("connection failed!!!")   // want "log message should not contain special characters: !"
	slog.Warn("something went wrong...") // want "log message should not contain special characters: ."

	// правило 4: чувствительные данные в строковых литералах
	slog.Info("user authenticated")   // корректно
	slog.Info("user password secret") // want `log message may contain sensitive data`
	slog.Debug("apikey abc")          // want `log message may contain sensitive data`
	slog.Info("token mytoken")        // want `log message may contain sensitive data`

	// правило 4: чувствительные данные через конкатенацию с переменными
	password := "secret123"
	apiKey := "key-abc"
	token := "tok-123"
	slog.Info("user " + password) // want `log message concatenates potentially sensitive variable`
	slog.Debug("key " + apiKey)   // want `log message concatenates potentially sensitive variable`
	slog.Info("auth " + token)    // want `log message concatenates potentially sensitive variable`

	// корректные лог-сообщения
	slog.Info("request completed successfully")
	slog.Debug("processing batch of items")
	slog.Warn("retrying operation attempt three")
}
