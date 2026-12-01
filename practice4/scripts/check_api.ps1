param([string]$BaseUrl = 'http://127.0.0.1:8080')
$ErrorActionPreference = 'Stop'
$base = "$BaseUrl/api/v1/devices"
function Send-Request($Method, $Uri, $Body, $Expected) {
    $argsMap = @{ Method = $Method; Uri = $Uri; UseBasicParsing = $true; ErrorAction = 'Stop' }
    if ($null -ne $Body) { $argsMap.ContentType = 'application/json'; $argsMap.Body = $Body }
    try { $response = Invoke-WebRequest @argsMap } catch {
        if ($null -eq $_.Exception.Response) { throw }
        $actual = [int]$_.Exception.Response.StatusCode
        Write-Host "$Method $Uri -> $actual $($_.Exception.Response.StatusDescription)"
        if ($actual -ne $Expected) { throw }
        return
    }
    Write-Host "$Method $Uri -> $($response.StatusCode) $($response.StatusDescription)"
    if ($response.Content) { Write-Host $response.Content }
    if ([int]$response.StatusCode -ne $Expected) { throw 'Unexpected status' }
    return $response
}
$body = @{name='Lab Thermal Sensor';ip_address='192.168.1.52';type='sensor';status='online'} | ConvertTo-Json
$created = Send-Request 'POST' $base $body 201
$id = ($created.Content | ConvertFrom-Json).id
$null = Send-Request 'GET' $base $null 200
$null = Send-Request 'GET' "$base/$id" $null 200
$updated = @{name='Lab Thermal Sensor 2';ip_address='192.168.1.53';type='sensor';status='offline'} | ConvertTo-Json
$null = Send-Request 'PUT' "$base/$id" $updated 200
$null = Send-Request 'DELETE' "$base/$id" $null 204
$null = Send-Request 'GET' "$base/$id" $null 404
$null = Send-Request 'POST' $base '{}' 400
Write-Host '[PASS] CRUD and validation checks completed'
