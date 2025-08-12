# aPlay - 嵌入式音乐播放器

这是一个使用 Go 语言和 Fyne GUI 库开发的简单音乐播放器。它能够将音频文件（例如 `星座になれたら - 結束バンド`）嵌入到编译后的可执行文件中，从而实现无需外部音频文件即可播放音乐的功能。

## 特性

*   **嵌入式音频**: 音频文件直接嵌入到程序中，方便分发。
*   **简单 GUI**: 提供播放/暂停按钮和状态显示。
*   **循环播放**: 音乐播放完毕后会自动循环。

## 如何构建和运行

### 前提条件

*   Go 1.22 或更高版本
*   Git (可选，用于克隆仓库)

### 构建步骤

1.  **克隆仓库 (如果尚未克隆)**:
    ```bash
    git clone https://github.com/ra1nyxin/aPlayOne.git
    cd aPlayOne
    ```
2.  **下载依赖**:
    ```bash
    go mod tidy
    ```
3.  **构建可执行文件**:
    ```bash
    go build -ldflags "-s -w" -o aPlay.exe main.go
    ```
    这将在当前目录生成一个名为 `aPlay.exe` (Windows) 或 `aPlay` (Linux/macOS) 的可执行文件。

### 运行程序

直接运行生成的可执行文件：
```bash
./aPlay.exe # Windows
./aPlay     # Linux/macOS
```

---

# aPlay - Embedded Music Player

This is a simple music player developed using Go language and Fyne GUI library. It can embed audio files (e.g., `星座になれたら - 結束バンド`) directly into the compiled executable, allowing music playback without external audio files.

## Features

*   **Embedded Audio**: Audio files are embedded directly into the application for easy distribution.
*   **Simple GUI**: Provides play/pause button and status display.
*   **Loop Playback**: Music will loop automatically after finishing.

## How to Build and Run

### Prerequisites

*   Go 1.22 or higher
*   Git (Optional, for cloning the repository)

### Build Steps

1.  **Clone the repository (if not already cloned)**:
    ```bash
    git clone https://github.com/ra1nyxin/aPlayOne.git
    cd aPlayOne
    ```
2.  **Download dependencies**:
    ```bash
    go mod tidy
    ```
3.  **Build the executable**:
    ```bash
    go build -ldflags "-s -w" -o aPlay.exe main.go
    ```
    This will generate an executable named `aPlay.exe` (Windows) or `aPlay` (Linux/macOS) in the current directory.

### Run the Application

Execute the generated executable directly:
```bash
./aPlay.exe # Windows
./aPlay     # Linux/macOS
