param(
    [PSCredential]$Credencial
)

$ErrorActionPreference = 'Stop'
$crud = Split-Path -Parent $PSScriptRoot
$directorio = Join-Path $crud 'bin'
$exe = Join-Path $directorio 'sincronizar-precios.exe'
$log = Join-Path $directorio 'sincronizar-precios.log'

Push-Location -LiteralPath $crud
try {
    if ((Get-TimeZone).Id -ne 'SA Pacific Standard Time') {
        throw 'Configura Windows en la zona (UTC-05:00) Bogota, Lima, Quito antes de registrar la tarea.'
    }
    New-Item -ItemType Directory -Force -Path $directorio | Out-Null
    & go build -o $exe ./cmd/sincronizar-precios
    if ($LASTEXITCODE -ne 0) {
        throw 'Fallo la compilacion del sincronizador.'
    }

    $argumentos = '-programada -log "{0}"' -f $log
    $accion = New-ScheduledTaskAction -Execute $exe -Argument $argumentos -WorkingDirectory $crud
    $inicio = [datetime]::Today.AddHours(20)
    $horario = New-ScheduledTaskTrigger -Weekly -DaysOfWeek Tuesday, Thursday -At $inicio
    $horario.StartBoundary = $inicio.ToString('yyyy-MM-ddTHH:mm:ss', [Globalization.CultureInfo]::InvariantCulture)
    $opciones = New-ScheduledTaskSettingsSet -MultipleInstances IgnoreNew -ExecutionTimeLimit (New-TimeSpan -Minutes 3) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
    $tarea = @{
        TaskName = 'AgroCampo - Sincronizar precios Subacasanare'
        Action = $accion
        Trigger = $horario
        Settings = $opciones
        Force = $true
    }
    if ($Credencial) {
        Register-ScheduledTask @tarea -User $Credencial.UserName -Password ($Credencial.GetNetworkCredential().Password)
    } else {
        $usuario = [System.Security.Principal.WindowsIdentity]::GetCurrent().Name
        $principal = New-ScheduledTaskPrincipal -UserId $usuario -LogonType Interactive
        Register-ScheduledTask @tarea -Principal $principal
    }
} finally {
    Pop-Location
}
