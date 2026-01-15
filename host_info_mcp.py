from mcp.server import FastMCP
import hardware_info
from hardware_info import get_os_info, get_cpu_info, get_memory_info, get_disk_info, get_network_info

# 创建get_host_info函数来整合所有硬件信息
def get_host_info():
    """获取所有主机硬件信息"""
    return {
        "操作系统信息": get_os_info(),
        "CPU信息": get_cpu_info(),
        "内存信息": get_memory_info(),
        "磁盘信息": get_disk_info(),
        "网络信息": get_network_info()
    }

mcp = FastMCP()
mcp.add_tool(get_host_info)


def main():
    mcp.run("stdio")


if __name__ == "__main__":
    main()