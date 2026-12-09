# Агент
Собран минимальный ReAct цикл агента

# Трейсинг
В Eino колбэки строятся через callbacks.NewHandlerBuilder() с пятью точками (OnStart, OnEnd, OnError и два стриминговых варианта), а глобальная регистрация через callbacks.AppendGlobalHandlers работает и для компонентов, и для графов — значит, трейсится будет весь ReAct-цикл целиком без изменений в логике агента cloudwego.iocloudwego.io. Phoenix при этом принимает обычный OTLP — порт 4317 (gRPC) для трейсов и 6006 для UI arize.com.

docker run -d --name phoenix   -p 6006:6006 -p 4317:4317   -v phoenix_data:/phoenix_storage   -e PHOENIX_ENABLE_AUTH=False   arizephoenix/phoenix:latest

# eval-кейсы
 promptfoo умеет дёргать модели напрямую, но мы тестируем агента, а не модель. Значит, promptfoo должен уметь вызывать наш Go-код. Проще всего — через HTTP: оборачиваем агента в мини-сервер, и promptfoo дергает его как custom HTTP-провайдер.
## Установка promptfoo
npm install -g promptfoo@latest
promptfoo --version
## Обернем агента в HTTP сервер
Чтобы удобно было дергать агента - оберачиваем его в HTTP сервер:
    mux := http.NewServeMux()
	mux.HandleFunc("/ask", func(w http.ResponseWriter, r *http.Request))

Curl запрос:
    curl -X POST http://localhost:8080/ask -d '{"q":"Сколько будет 2 + 2?"}'

## Запуск promptfoo

promptfoo eval --no-cache
promptfoo eval --repeat 3 --no-cache  // Каждый кейс прогоняется трижды: видно, стабилен ли агент
promptfoo view — в веб-интерфейсе откройте любой кейс: там виден полный JSON-ответ с latency_ms, плюс сравнение повторов между собой
Экспорт: promptfoo eval --repeat 3 --no-cache -o results.json (или -o results.csv)

