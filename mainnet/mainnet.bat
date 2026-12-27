@echo off
cd /d D:\ucn\mainnet
D:\ucn\build\ucnd.exe -chain ucn-mainnet-1 -key node.key -port 5001 -rpc 127.0.0.1:8546 -db D:\ucn\mainnet\node.db
pause