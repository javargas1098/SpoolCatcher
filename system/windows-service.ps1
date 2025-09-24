# Registro simple como Tarea Programada al iniciar sesión (para demo)
$Action = New-ScheduledTaskAction -Execute "C:\\spoolcatcher\\bin\\spoolcatcher.exe" -Argument "--config C:\\spoolcatcher\\config.yaml"
$Trigger = New-ScheduledTaskTrigger -AtLogOn
Register-ScheduledTask -TaskName "SpoolCatcher" -Action $Action -Trigger $Trigger -RunLevel Highest -Description "RAW/9100 listener to TXT"