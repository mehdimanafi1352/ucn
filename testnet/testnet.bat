@echo off
cd /d D:\ucn\testnet
D:\ucn\build\ucnd.exe -chain ucn-testnet-1 -key node.key -port 4001 -rpc 127.0.0.1:8545 -db D:\ucn\testnet\node.db
pause