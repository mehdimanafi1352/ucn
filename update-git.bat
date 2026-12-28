```bat
@echo off
cd /d D:\ucn

echo Updating UCN on GitHub...

git add -A
git commit -m "Update UCN"
git push

echo.
echo Update process finished.
pause
```