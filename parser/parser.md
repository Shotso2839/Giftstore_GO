# giftstore2 Go Parser

Этот инструмент скачивает ВСЮ статику (gifts, модели, символы, бэкраунды, оригиналы) через https://api.changes.tg

- Для каждого подарка загружает всё, что уникально (без дублирования!)
- Структурирует статику аналогично python-парсеру
- Формирует файл static/gifts.json (индекс)

## Использование

1. `cd parser`
2. `go run main.go`
3. По завершении все ресурсы и данные будут в директории `../static` (или как указано в main.go)

## Структура выходных файлов
```
static/
  <gift_slug>/
    model/
      model_*.tgs/json/png
    symbol/
      symbol_*.tgs/json/png
    backdrop/
      <name>.json
    original/
      *.tgs/json/png
    info.json  # описание структуры gift, как и в python парсере
  gifts.json   # все подарки
```

Для быстрых изменений скрипта смотри process_gift.go и helpers.go.

---
