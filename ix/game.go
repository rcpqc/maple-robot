package ix

import "os/exec"

// GamePackage 冒险岛手游包名.
const GamePackage = "com.tencent.tmgp.maplem"

// StopGame 强制停止游戏进程.
func StopGame() error {
	return exec.Command("adb", "shell", "am", "force-stop", GamePackage).Run()
}

// StartGame 启动游戏.
func StartGame() error {
	return exec.Command("adb", "shell", "monkey",
		"-p", GamePackage, "-c", "android.intent.category.LAUNCHER", "1").Run()
}

// RestartGame 重启游戏: 先强制停止, 再重新启动.
func RestartGame() error {
	if err := StopGame(); err != nil {
		return err
	}
	return StartGame()
}
