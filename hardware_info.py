import platform
import psutil
import os
import socket
import json

def get_os_info():
    """获取操作系统信息"""
    info = {}
    info['系统名称'] = platform.system()
    info['系统版本'] = platform.version()
    info['系统架构'] = platform.machine()
    info['主机名'] = platform.node()
    info['Python版本'] = platform.python_version()
    return info

def get_cpu_info():
    """获取CPU信息"""
    info = {}
    info['CPU型号'] = platform.processor()
    info['物理核心数'] = psutil.cpu_count(logical=False)
    info['逻辑核心数'] = psutil.cpu_count(logical=True)
    info['CPU使用率'] = f"{psutil.cpu_percent(interval=1)}%"
    return info

def get_memory_info():
    """获取内存信息"""
    info = {}
    memory = psutil.virtual_memory()
    info['总内存'] = f"{round(memory.total / (1024 ** 3), 2)} GB"
    info['已用内存'] = f"{round(memory.used / (1024 ** 3), 2)} GB"
    info['可用内存'] = f"{round(memory.available / (1024 ** 3), 2)} GB"
    info['内存使用率'] = f"{memory.percent}%"
    return info

def get_disk_info():
    """获取磁盘信息"""
    info = {}
    partitions = psutil.disk_partitions()
    disk_info_list = []
    
    for partition in partitions:
        if os.name == 'nt':
            # Windows系统，只显示本地磁盘
            if 'fixed' in partition.opts:
                try:
                    usage = psutil.disk_usage(partition.mountpoint)
                    disk_info = {
                        '设备': partition.device,
                        '挂载点': partition.mountpoint,
                        '文件系统': partition.fstype,
                        '总大小': f"{round(usage.total / (1024 ** 3), 2)} GB",
                        '已用大小': f"{round(usage.used / (1024 ** 3), 2)} GB",
                        '可用大小': f"{round(usage.free / (1024 ** 3), 2)} GB",
                        '使用率': f"{usage.percent}%"
                    }
                    disk_info_list.append(disk_info)
                except PermissionError:
                    continue
        else:
            # Linux系统
            try:
                usage = psutil.disk_usage(partition.mountpoint)
                disk_info = {
                    '设备': partition.device,
                    '挂载点': partition.mountpoint,
                    '文件系统': partition.fstype,
                    '总大小': f"{round(usage.total / (1024 ** 3), 2)} GB",
                    '已用大小': f"{round(usage.used / (1024 ** 3), 2)} GB",
                    '可用大小': f"{round(usage.free / (1024 ** 3), 2)} GB",
                    '使用率': f"{usage.percent}%"
                }
                disk_info_list.append(disk_info)
            except PermissionError:
                continue
    
    info['磁盘分区'] = disk_info_list
    return info

def get_network_info():
    """获取网络信息"""
    info = {}
    info['主机名'] = socket.gethostname()
    try:
        info['IP地址'] = socket.gethostbyname(socket.gethostname())
    except socket.gaierror:
        info['IP地址'] = '无法获取'
    
    # 获取网络接口信息
    net_interfaces = psutil.net_if_addrs()
    interfaces_info = []
    
    for interface_name, addresses in net_interfaces.items():
        interface_data = {
            '接口名称': interface_name,
            'IP地址': [],
            'MAC地址': ''
        }
        
        for address in addresses:
            if address.family == socket.AF_INET:
                interface_data['IP地址'].append(address.address)
            elif hasattr(address, 'address') and ':' in address.address:  # MAC地址
                interface_data['MAC地址'] = address.address
        
        interfaces_info.append(interface_data)
    
    info['网络接口'] = interfaces_info
    return info

def print_info(info, title):
    """打印信息"""
    print(f"\n{title}:")
    print("=" * 50)
    for key, value in info.items():
        if isinstance(value, list):
            if value and isinstance(value[0], dict):
                if '设备' in value[0]:  # 磁盘信息
                    print(f"{key}:")
                    print("-" * 40)
                    for i, item in enumerate(value, 1):
                        print(f"磁盘 {i}: {item['设备']} ({item['文件系统']})")
                        print(f"  ├─ 挂载点: {item['挂载点']}")
                        print(f"  ├─ 总大小: {item['总大小']}")
                        print(f"  ├─ 已用大小: {item['已用大小']}")
                        print(f"  ├─ 可用大小: {item['可用大小']}")
                        print(f"  └─ 使用率: {item['使用率']}")
                        if i < len(value):
                            print()
                elif '接口名称' in value[0]:  # 网络接口信息
                    print(f"{key}:")
                    print("-" * 40)
                    for item in value:
                        print(f"接口名称: {item['接口名称']}")
                        print(f"  ├─ IP地址: {', '.join(item['IP地址'])}")
                        print(f"  └─ MAC地址: {item['MAC地址']}")
                        print()
        else:
            # 优化键名显示，使其更友好
            friendly_key = key.replace('系统名称', '操作系统')
            friendly_key = friendly_key.replace('系统版本', '版本')
            friendly_key = friendly_key.replace('系统架构', '架构')
            friendly_key = friendly_key.replace('物理核心数', '物理核心')
            friendly_key = friendly_key.replace('逻辑核心数', '逻辑核心')
            friendly_key = friendly_key.replace('CPU使用率', '使用率')
            
            print(f"{friendly_key}: {value}")

def main():
    """主函数"""
    # 获取所有硬件信息
    all_info = {
        "操作系统信息": get_os_info(),
        "CPU信息": get_cpu_info(),
        "内存信息": get_memory_info(),
        "磁盘信息": get_disk_info(),
        "网络信息": get_network_info()
    }
    
    # 输出JSON格式
    print(json.dumps(all_info, ensure_ascii=False, indent=4))

if __name__ == "__main__":
    main()
