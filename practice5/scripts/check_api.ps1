$ErrorActionPreference = 'Stop'
$base = 'http://localhost:8080/api/v1'
function Check($name, $method, $path, $expected, $body = $null, $token = '') {
    $args = @{ Uri = "$base$path"; Method = $method; UseBasicParsing = $true; ErrorAction = 'Stop' }
    if ($null -ne $body) { $args.ContentType = 'application/json'; $args.Body = ($body | ConvertTo-Json -Compress) }
    if ($token) { $args.Headers = @{ Authorization = "Bearer $token" } }
    try { $r = Invoke-WebRequest @args; $status = [int]$r.StatusCode; $content = $r.Content }
    catch { if (!$_.Exception.Response) { throw }; $status = [int]$_.Exception.Response.StatusCode; $content = $_.ErrorDetails.Message }
    Write-Host "`n[$name] $method $path -> $status (expected $expected)"
    if ($name -eq 'Login' -and $status -eq 200) { Write-Host '{"token":"[hidden]"}' } elseif ($content) { try { Write-Host ($content | ConvertFrom-Json | ConvertTo-Json -Depth 10) } catch { Write-Host $content } }
    if ($status -ne $expected) { throw "Unexpected status: $status" }
    if ($content -and $status -lt 300) { return ($content | ConvertFrom-Json) }
}
$credentials = @{ email = "engineer-$([guid]::NewGuid().ToString('N').Substring(0,8))@example.com"; password = 'LocalDemo123!' }
$user = Check 'Register' POST '/auth/register' 201 $credentials
$login = Check 'Login' POST '/auth/login' 200 $credentials
$token = $login.token
$i = Check 'Create' POST '/incidents' 201 @{ title='Switch connection failure'; description='Network switch stopped responding'; priority='critical' } $token
if ($i.user_id -ne $user.id) { throw 'Incorrect incident author' }
$null = Check 'List' GET '/incidents' 200
$null = Check 'Get by ID' GET "/incidents/$($i.id)" 200
$null = Check 'Validation' POST '/incidents' 400 @{title='Invalid priority'; description='Validation example'; priority='urgent'} $token
$null = Check 'Without JWT' DELETE "/incidents/$($i.id)" 401
$null = Check 'Still exists' GET "/incidents/$($i.id)" 200
$updated = Check 'Update' PATCH "/incidents/$($i.id)/status" 200 @{status='in_progress'} $token
if ($updated.status -ne 'in_progress') { throw 'Incorrect status' }
$null = Check 'Delete' DELETE "/incidents/$($i.id)" 204 $null $token
$null = Check 'Not found' GET "/incidents/$($i.id)" 404
Write-Host "`nAll API checks passed."
