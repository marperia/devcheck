@echo off
setlocal
set "ARCH=%PROCESSOR_ARCHITECTURE%"
if defined PROCESSOR_ARCHITEW6432 set "ARCH=%PROCESSOR_ARCHITEW6432%"
set "TARGET="
if /i "%ARCH%"=="AMD64" set "TARGET=amd64"
if /i "%ARCH%"=="x86" set "TARGET=386"
if /i "%ARCH%"=="ARM64" set "TARGET=arm64"
if not defined TARGET goto missing
set "EXE=%~dp0installers\devcheck-installer-windows-%TARGET%.exe"
if not exist "%EXE%" goto missing
"%EXE%" %*
set "RESULT=%ERRORLEVEL%"
if not "%RESULT%"=="0" if "%~1"=="" pause
exit /b %RESULT%
:missing
echo No prebuilt installer for Windows %ARCH%.
echo See installers\README.md for available binaries.
if "%~1"=="" pause
exit /b 1
