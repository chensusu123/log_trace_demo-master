@echo off
chcp 65001 > nul
echo.
echo 🚀 启动电商系统 (本地模式)...
set mysql_host=localhost
set mysql_password=123456
set redis_password=""
set redis_host=localhost

REM 检查Go环境
echo 🔍 检查运行环境...
go version > nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ Go 未安装或未配置到PATH，请先安装Go 1.19+
    echo    下载地址: https://golang.org/dl/
    pause
    exit /b 1
)
echo ✅ Go 环境检查通过

REM 初始化数据库
echo 🗄️  初始化数据库...
mysql -h  %mysql_host%  -P 3306 -u root -p%mysql_password% < init.sql
if %errorlevel% neq 0 (
    echo ❌ 数据库初始化失败
)
echo ✅ 数据库初始化完成

REM 停止可能存在的旧进程
echo 🧹 清理旧进程...
taskkill /f /im user-service.exe > nul 2>&1
taskkill /f /im product-service.exe > nul 2>&1
taskkill /f /im order-service.exe > nul 2>&1

REM 下载依赖
echo 📦 下载Go依赖包...
go mod download
if %errorlevel% neq 0 (
    echo ❌ 依赖下载失败，请检查网络连接
    pause
    exit /b 1
)

REM 编译服务
echo 🏗️  编译用户服务...
cd ..
cd user-service
go build -o user-service.exe main.go
if %errorlevel% neq 0 (
    echo ❌ 用户服务编译失败
    cd ..
    pause
    exit /b 1
)
cd ..

echo 🏗️  编译商品服务...
cd ./product-service
go build -o product-service.exe main.go
if %errorlevel% neq 0 (
    echo ❌ 商品服务编译失败
    cd ..
    pause
    exit /b 1
)
cd ..

echo 🏗️  编译订单服务...
cd ./order-service
go build -o order-service.exe main.go
if %errorlevel% neq 0 (
    echo ❌ 订单服务编译失败
    cd ..
    pause
    exit /b 1
)
cd ..

REM 启动服务
echo 🌟 启动微服务...

echo 🚀 启动用户服务 (端口8081)...
cd user-service
start "用户服务" user-service.exe
cd ..
timeout /t 3 /nobreak > nul

echo 🚀 启动商品服务 (端口8082)...
cd product-service
start "商品服务" product-service.exe
cd ..
timeout /t 3 /nobreak > nul

echo 🚀 启动订单服务 (端口8083)...
cd order-service
start "订单服务" order-service.exe
cd ..

REM 等待服务启动
echo ⏳ 等待服务启动完成...
timeout /t 10 /nobreak > nul

REM 检查服务状态
echo 📊 检查服务状态...
echo -----------------------------------

REM 检查用户服务
curl -s -o nul -w "用户服务状态码: %%{http_code}" http://localhost:8081/health
if %errorlevel% equ 0 (
    echo - ✅ 用户服务: http://localhost:8081 ^(正常^)
) else (
    echo - ❌ 用户服务: http://localhost:8081 ^(异常^)
)

echo.

REM 检查商品服务
curl -s -o nul -w "商品服务状态码: %%{http_code}" http://localhost:8082/health
if %errorlevel% equ 0 (
    echo - ✅ 商品服务: http://localhost:8082 ^(正常^)
) else (
    echo - ❌ 商品服务: http://localhost:8082 ^(异常^)
)

echo.

REM 检查订单服务
curl -s -o nul -w "订单服务状态码: %%{http_code}" http://localhost:8083/health
if %errorlevel% equ 0 (
    echo - ✅ 订单服务: http://localhost:8083 ^(正常^)
) else (
    echo - ❌ 订单服务: http://localhost:8083 ^(异常^)
)

echo.
echo -----------------------------------
echo 🎉 系统启动完成!
echo.
echo 📚 API文档和测试:
echo   运行测试脚本: .\scripts\test-api.ps1
echo   或运行批处理: .\scripts\test-api.bat
echo.
echo 📊 服务地址:
echo   用户服务: http://localhost:8081
echo   商品服务: http://localhost:8082  
echo   订单服务: http://localhost:8083
echo.
echo 🛠️  管理命令:
echo   停止所有服务: taskkill /f /im user-service.exe ^& taskkill /f /im product-service.exe ^& taskkill /f /im order-service.exe
echo   查看进程: tasklist ^| findstr service.exe
echo.
echo 💡 提示: 服务日志在各自的控制台窗口中显示
echo        按Ctrl+C可停止对应服务
echo.
pause
