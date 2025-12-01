# Changelog

## 2025-12-01 - Добавлены тесты корректности и CPU профилирование

### Новые возможности

#### 1. Тесты корректности (`benchmark_test.go`)
- **`TestCorrectness`** — проверяет, что все 11 версий дают идентичный результат
- Использует кастомные функции сравнения (`specsEqual`, `rulesEqual`, `stringSlicesEqual`)
- Корректно обрабатывает случаи, когда `nil` и `[]` должны считаться эквивалентными
- Выводит детальную диагностику при обнаружении различий

**Запуск:**
```bash
go test -v -run TestCorrectness
```

#### 2. CPU профилирование (`runner.go`)
- Автоматическое создание `cpu.prof` при запуске `go run .`
- Обработка ошибок при создании файла профиля
- Подсказки по анализу профиля в выводе программы

**Использование:**
```bash
go run .                    # Создаёт cpu.prof
go tool pprof cpu.prof      # Анализ профиля
```

#### 3. Документация (`TESTING.md`)
Новый файл с инструкциями по:
- Запуску тестов корректности
- CPU профилированию (автоматическому и через бенчмарки)
- Memory профилированию
- Escape analysis
- Сравнению бенчмарков с помощью `benchstat`

### Исправления багов

#### Отсутствие проверки `CharValue != nil` в комбинациях
**Файлы:** `combinations.go`

**Проблема:** В версиях `1a+2+3`, `1b+2+3`, `1a+2`, `1b+2` отсутствовала проверка `item.CharValue != nil` при фильтрации по `Type_ == "FOO_BAR"`.

**Исправление:** Добавлена проверка во всех местах:
```go
// Было:
if item.Type_ == "FOO_BAR" {

// Стало:
if item.Type_ == "FOO_BAR" && item.CharValue != nil {
```

**Затронутые функции:**
- `GetRules1a()` (строка 35)
- `GetRules1b()` (строка 62)
- `MakeBucketSpec1a_2()` (строка 158)
- `MakeBucketSpec1b_2()` (строка 187)

### Обновления

- **README.md** — добавлена ссылка на `TESTING.md`
- **.gitignore** — уже содержал правила для `*.prof` и `cpu.prof`

### Результаты тестов

Все тесты корректности **PASSED** ✅

```
=== RUN   TestCorrectness
=== RUN   TestCorrectness/1a
=== RUN   TestCorrectness/1b
=== RUN   TestCorrectness/2
=== RUN   TestCorrectness/3
=== RUN   TestCorrectness/1a+2+3
=== RUN   TestCorrectness/1b+2+3
=== RUN   TestCorrectness/1a+3
=== RUN   TestCorrectness/1b+3
=== RUN   TestCorrectness/1a+2
=== RUN   TestCorrectness/1b+2
=== RUN   TestCorrectness/2+3
--- PASS: TestCorrectness (0.00s)
```

### Педагогическая ценность

Эти изменения демонстрируют:

1. **Важность тестирования** — тесты обнаружили реальный баг в реализации
2. **Особенности Go** — различие между `nil` и `[]` при сравнении
3. **Профилирование** — как измерять реальное потребление CPU
4. **Глубокое копирование** — необходимость для корректных тестов

### Следующие шаги

Рекомендуемые улучшения:
- [ ] Добавить escape analysis в CI/CD
- [ ] Создать benchstat сравнения для разных версий Go
- [ ] Добавить memory профилирование в `runner.go`
- [ ] Написать property-based тесты с помощью `testing/quick`
