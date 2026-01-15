import subprocess
import json

# 运行host_info_mcp.py并发送请求
process = subprocess.Popen(
    ['python', 'host_info_mcp.py'],
    stdin=subprocess.PIPE,
    stdout=subprocess.PIPE,
    stderr=subprocess.PIPE,
    text=True
)

# 发送请求
request = json.dumps({
    "toolcall": {
        "thought": "获取主机硬件信息",
        "name": "get_host_info",
        "query_language": "zh-CN",
        "params": {}
    }
})

# 发送请求并获取响应
stdout, stderr = process.communicate(input=request + '\n')

# 打印结果
print("输出:")
print(stdout)

if stderr:
    print("错误:")
    print(stderr)