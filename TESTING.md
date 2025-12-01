# Тестирование и профилирование

## Тесты корректности

Проверяют, что все версии оптимизаций дают идентичный результат:

```bash
# Запуск всех тестов
go test -v

# Только тест корректности
go test -v -run TestCorrectness
```

### Что проверяется

- Все 11 версий сравниваются с `Original`
- Используется `reflect.DeepEqual` для глубокого сравнения
- При ошибке выводится детальная диагностика различий

## CPU профилирование

### Автоматическое профилирование

При запуске `go run .` автоматически создаётся файл `cpu.prof`:

```bash
go run .
```

### Анализ профиля

```bash
# Интерактивный режим
go tool pprof cpu.prof

# Команды в pprof:
(pprof) top10              # Топ-10 функций по CPU
(pprof) top10 -cum         # По кумулятивному времени
(pprof) list MakeBucket    # Исходный код с аннотациями
(pprof) web                # Визуализация графа (требует graphviz)
```

### Сравнение профилей

```bash
# Запустить несколько раз и сравнить
go run . && mv cpu.prof cpu_run1.prof
go run . && mv cpu.prof cpu_run2.prof

go tool pprof -base cpu_run1.prof cpu_run2.prof
```

## Бенчмарки Go

### Запуск всех бенчмарков

```bash
go test -bench=. -benchmem
```

### Запуск конкретной версии

```bash
# Только Original
go test -bench=BenchmarkOriginal -benchmem

# Только комбинации
go test -bench=Benchmark1a2_3 -benchmem
```

### Профилирование через бенчмарки

```bash
# CPU профиль
go test -bench=BenchmarkOriginal -cpuprofile=cpu_bench.prof
go tool pprof cpu_bench.prof

# Memory профиль
go test -bench=BenchmarkOriginal -memprofile=mem_bench.prof
go tool pprof mem_bench.prof
```

### Сравнение бенчмарков

```bash
# Установить benchstat
go install golang.org/x/perf/cmd/benchstat@latest

# Запустить бенчмарки несколько раз
go test -bench=. -benchmem -count=5 > bench_old.txt
# Внести изменения в код
go test -bench=. -benchmem -count=5 > bench_new.txt

# Сравнить результаты
benchstat bench_old.txt bench_new.txt
```

## Escape analysis

Проверка, что аллоцируется на heap:

```bash
# Полный анализ
go build -gcflags="-m -m" 2>&1 | grep "escapes to heap"

# Для конкретного файла
go build -gcflags="-m" versions.go 2>&1 | grep "escapes"
```

## Полезные команды

```bash
# Очистить кеш тестов
go clean -testcache

# Запустить тесты с race detector
go test -race

# Покрытие кода
go test -cover
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```
