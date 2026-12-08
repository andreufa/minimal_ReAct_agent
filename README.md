# Агент
Собран минимальный ReAct цикл агента

# Трейсинг
В Eino колбэки строятся через callbacks.NewHandlerBuilder() с пятью точками (OnStart, OnEnd, OnError и два стриминговых варианта), а глобальная регистрация через callbacks.AppendGlobalHandlers работает и для компонентов, и для графов — значит, трейсится будет весь ReAct-цикл целиком без изменений в логике агента cloudwego.iocloudwego.io. Phoenix при этом принимает обычный OTLP — порт 4317 (gRPC) для трейсов и 6006 для UI arize.com.

docker run -d --name phoenix   -p 6006:6006 -p 4317:4317   -v phoenix_data:/phoenix_storage   -e PHOENIX_ENABLE_AUTH=False   arizephoenix/phoenix:latest