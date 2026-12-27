@echo off
cd /d D:\ucn\testnet
D:\ucn\build\ucnd.exe -chain ucn-testnet-1 -key node.key -port 4001 -rpc 127.0.0.1:8545 -advertise /ip4/57.128.202.65/tcp/4001
pause