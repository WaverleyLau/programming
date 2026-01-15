try:
    import psutil
    print("psutil库已安装")
except ImportError:
    print("psutil库未安装")

try:
    import platform
    print("platform库已安装")
except ImportError:
    print("platform库未安装")

try:
    import os
    print("os库已安装")
except ImportError:
    print("os库未安装")

try:
    import socket
    print("socket库已安装")
except ImportError:
    print("socket库未安装")
