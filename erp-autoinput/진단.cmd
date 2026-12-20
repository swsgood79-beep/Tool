@echo off
cd /d "%~dp0"
runtime\python.exe -E -s -B erp_auto_input.py
pause
