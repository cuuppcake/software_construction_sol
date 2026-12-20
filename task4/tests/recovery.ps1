$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
$base = 'http://127.0.0.1:8080'
$headers = @{'X-User-ID' = [guid]::NewGuid().ToString()}

function Invoke-MarketSql($role, $query) {
    $result = docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -Atq -U $role -d "${role}_db" -c $query
    if ($LASTEXITCODE -ne 0) { throw 'Ошибка запроса к базе' }
    return $result
}

function Wait-MarketCondition([scriptblock]$condition) {
    for ($i = 0; $i -lt 100; $i++) {
        if (& $condition) { return }
        Start-Sleep -Milliseconds 400
    }
    throw "Не выполнено условие $condition"
}

function Get-MarketStatus {
    (Invoke-RestMethod "$base/orders/$id/status" -Headers $headers).status
}

function Assert-MarketBalance($expected) {
    $balance = (Invoke-RestMethod "$base/accounts/balance" -Headers $headers).balance
    if ($balance -ne $expected) { throw "Баланс $balance вместо $expected" }
}

Invoke-RestMethod "$base/accounts" -Method Post -Headers $headers | Out-Null
Invoke-RestMethod "$base/accounts/top-ups" -Method Post -Headers $headers -ContentType application/json -Body '{"amount":10000}' | Out-Null
$name = 'test_' + [guid]::NewGuid().ToString('N')
try {
    docker compose stop rabbit
    if ($LASTEXITCODE -ne 0) { throw 'Не удалось остановить брокер' }
    $order = Invoke-RestMethod "$base/orders" -Method Post -Headers $headers -ContentType application/json -Body '{"amount":3000}'
    $id = [guid]$order.id
    if ((Get-MarketStatus) -ne 'NEW') { throw 'Ожидался новый заказ' }
    #отклоняем запись результата только для тестового заказа
    Invoke-MarketSql payments "ALTER TABLE outbox ADD CONSTRAINT $name CHECK (order_id <> '$id') NOT VALID"
    try {
        docker compose start rabbit
        Wait-MarketCondition { (Invoke-MarketSql payments "SELECT count(*) FROM inbox WHERE order_id='$id' AND processed_at IS NULL") -eq '1' }
        Start-Sleep -Seconds 2
        Assert-MarketBalance 10000
        if ((Get-MarketStatus) -ne 'NEW') { throw 'Ожидался откат оплаты' }
        docker compose restart payments
        if ($LASTEXITCODE -ne 0) { throw 'Не удалось перезапустить сервис' }
    } finally {
        Invoke-MarketSql payments "ALTER TABLE outbox DROP CONSTRAINT IF EXISTS $name"
    }
} finally {
    docker compose start rabbit
}

Wait-MarketCondition { (Get-MarketStatus) -eq 'FINISHED' }
Assert-MarketBalance 7000
foreach ($change in @('', ", payload=jsonb_set(payload,'{message_id}',to_jsonb(gen_random_uuid()))")) {
    Invoke-MarketSql orders "UPDATE outbox SET sent_at=NULL $change WHERE order_id='$id'"
    Wait-MarketCondition { (Invoke-MarketSql orders "SELECT count(*) FROM outbox WHERE order_id='$id' AND sent_at IS NOT NULL") -eq '1' }
}
Start-Sleep -Seconds 2
Assert-MarketBalance 7000
if ((Invoke-MarketSql payments "SELECT count(*) FROM inbox WHERE order_id='$id' AND processed_at IS NOT NULL") -ne '1') { throw 'Ошибка обработки дубликатов' }
if ((Invoke-MarketSql payments "SELECT count(*) FROM outbox WHERE order_id='$id'") -ne '1') { throw 'Ошибка записи результата' }
Write-Output "Заказ $id обработан один раз, баланс 7000"
