@echo off
chcp 65001 >nul
set BASE=http://127.0.0.1:8080

echo.
echo === 1. PUT (expect HTTP 200, empty body) ===
curl -s -o NUL -w "PUT pet cat        -> HTTP %%{http_code}\n" -X PUT "%BASE%/pet?v=cat"
curl -s -o NUL -w "PUT pet dog        -> HTTP %%{http_code}\n" -X PUT "%BASE%/pet?v=dog"
curl -s -o NUL -w "PUT role manager   -> HTTP %%{http_code}\n" -X PUT "%BASE%/role?v=manager"
curl -s -o NUL -w "PUT role executive -> HTTP %%{http_code}\n" -X PUT "%BASE%/role?v=executive"

echo.
echo === 2. GET FIFO (expect cat, dog, 404, 404, manager, executive, 404) ===
echo|set /p="GET pet #1 -> " & curl -s "%BASE%/pet" & echo  [200]
echo|set /p="GET pet #2 -> " & curl -s "%BASE%/pet" & echo  [200]
curl -s -o NUL -w "GET pet #3 empty   -> HTTP %%{http_code}\n" "%BASE%/pet"
curl -s -o NUL -w "GET pet #4 empty   -> HTTP %%{http_code}\n" "%BASE%/pet"
echo|set /p="GET role #1 -> " & curl -s "%BASE%/role" & echo  [200]
echo|set /p="GET role #2 -> " & curl -s "%BASE%/role" & echo  [200]
curl -s -o NUL -w "GET role #3 empty  -> HTTP %%{http_code}\n" "%BASE%/role"

echo.
echo === 3. PUT without v (expect HTTP 400) ===
curl -s -o NUL -w "PUT no v -> HTTP %%{http_code}\n" -X PUT "%BASE%/test"

echo.
echo === 4. GET timeout=3, no message (expect HTTP 404 after 3 sec) ===
curl -s -o NUL -w "GET timeout 3s -> HTTP %%{http_code}\n" "%BASE%/wait?timeout=3"

echo.
echo DONE. All OK if you see: 200x4 / cat,dog,404,404 / manager,executive,404 / 400 / 404
echo.
