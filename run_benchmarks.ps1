# PowerShell скрипт для запуска всех бенчмарков

Write-Host "🚀 Запуск всех Go бенчмарков..." -ForegroundColor Green
Write-Host ""

$benchmarks = @(
    "BenchmarkOriginal",
    "Benchmark1a",
    "Benchmark1b",
    "Benchmark2",
    "Benchmark3",
    "Benchmark1a2_3",
    "Benchmark1b2_3",
    "Benchmark1a_3",
    "Benchmark1b_3",
    "Benchmark1a_2",
    "Benchmark1b_2",
    "Benchmark2_3"
)

$results = @()

foreach ($bench in $benchmarks) {
    Write-Host "⏳ Запуск $bench..." -ForegroundColor Cyan
    $output = go test -bench="^$bench$" -benchmem -benchtime=3s 2>&1
    $results += $output
    Write-Host ""
}

Write-Host "📊 ВСЕ РЕЗУЛЬТАТЫ:" -ForegroundColor Green
Write-Host "=" * 80
$results | ForEach-Object { Write-Host $_ }
Write-Host "=" * 80

# Сохраняем результаты в файл
$timestamp = Get-Date -Format "yyyy-MM-dd_HH-mm-ss"
$filename = "benchmark_go_results_$timestamp.txt"
$results | Out-File -FilePath $filename -Encoding UTF8

Write-Host ""
Write-Host "✅ Результаты сохранены в файл: $filename" -ForegroundColor Green
