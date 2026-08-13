# go-video-downloader
yt-dlp wrapper for golang with progressbar 
# 🎬 Go Video Downloader

A lightweight, high-performance command-line tool written in Go for downloading videos from various platforms using [`yt-dlp`](https://github.com/yt-dlp/yt-dlp). It features a real-time, customizable ANSI progress bar that displays download speed, current progress, and total file size.

![Go Version](https://img.shields.io/badge/Go-1.20%2B-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-blue.svg)

---

## ✨ Features

* 🚀 **Powered by `yt-dlp`**: Supports thousands of websites (YouTube, Vimeo, etc.).
* 🎨 **Custom ANSI Progress Bar**: High-precision progress indicator with custom color themes (Cyan / Pink).
* 📊 **Real-time Stats**: Displays accurate downloading speed ($\text{kB/s}$), current downloaded megabytes, and completion percentage.
* 📦 **Automatic Setup**: Automatically installs and handles the local `yt-dlp` binary dependency using [`go-ytdlp`](https://github.com/lrstanley/go-ytdlp).
* 🎥 **MP4 Conversion**: Automatically encodes video streams to widely compatible standard `.mp4` format.

---

## 📋 Prerequisites

Make sure you have **FFmpeg** installed on your system to handle video re-encoding smoothly:

* **Linux (Ubuntu/Debian):** `sudo apt install ffmpeg`
* **Linux (openSUSE):** `sudo zypper install ffmpeg`
* **macOS:** `brew install ffmpeg`
* **Windows:** Install via `choco install ffmpeg` or `winget install ffmpeg`

---

## 🚀 Installation & Usage

### 1. Clone the repository
```bash
git clone [https://github.com/mmlifo/go-video-downloader.git](https://github.com/mmlifo/go-video-downloader.git)
cd go-video-downloader
