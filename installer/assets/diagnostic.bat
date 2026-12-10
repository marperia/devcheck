@echo off
setlocal
set "BASE=%~dp0"
set "ARCH=%PROCESSOR_ARCHITECTURE%"
if defined PROCESSOR_ARCHITEW6432 set "ARCH=%PROCESSOR_ARCHITEW6432%"
set "EXE="
if /i "%ARCH%"=="AMD64" set "EXE=%BASE%bin\devcheck-windows-amd64.exe"
if /i "%ARCH%"=="ARM64" set "EXE=%BASE%bin\devcheck-windows-arm64.exe"
if /i "%ARCH%"=="x86" set "EXE=%BASE%bin\devcheck-windows-386.exe"
if defined EXE if exist "%EXE%" (
  "%EXE%" -out "%BASE%reports" %*
  if not errorlevel 1 exit /b 0
)
if /i "%~1"=="-android" (
  echo ADB mode requires a compatible devcheck binary.
  exit /b 1
)
set "REPORT=%BASE%reports\windows-fallback-%RANDOM%-%RANDOM%.txt"
if not exist "%BASE%reports" mkdir "%BASE%reports"
(
 echo ==== systeminfo ====
 systeminfo
 echo ==== CPU registry ====
 reg query "HKLM\HARDWARE\DESCRIPTION\System\CentralProcessor\0"
 echo ==== memory ====
 wmic memorychip get Capacity,Speed
 echo ==== storage ====
 wmic diskdrive get Model,Size,Status
 echo ==== graphics ====
 wmic path Win32_VideoController get Name,DriverVersion
 echo ==== network ====
 ipconfig /all
 echo ==== drivers ====
 driverquery
) > "%REPORT%" 2>&1
echo %REPORT%
