//go:build haiku

package xdg

import (
	"path/filepath"

	"github.com/adrg/xdg/internal/pathutil"
	"github.com/adrg/xdg/internal/userdirs"
)

// The base directories follow the Haiku directory layout (the paths
// find_directory() reports for the user and system hierarchies); the XDG
// environment variables still take precedence when set.

func initDirs(home string) {
	initBaseDirs(home)
	initUserDirs(home)
}

func initBaseDirs(home string) {
	userConfig := filepath.Join(home, "config")
	userNonPackaged := filepath.Join(userConfig, "non-packaged")

	// Initialize standard directories.
	baseDirs.dataHome = pathutil.EnvPath(envDataHome, filepath.Join(userNonPackaged, "data"))
	baseDirs.data = pathutil.EnvPathList(envDataDirs,
		filepath.Join(userConfig, "data"),
		"/boot/system/non-packaged/data",
		"/boot/system/data",
	)
	baseDirs.configHome = pathutil.EnvPath(envConfigHome, filepath.Join(userConfig, "settings"))
	baseDirs.config = pathutil.EnvPathList(envConfigDirs, "/boot/system/settings")
	baseDirs.stateHome = pathutil.EnvPath(envStateHome, filepath.Join(userConfig, "var"))
	baseDirs.cacheHome = pathutil.EnvPath(envCacheHome, filepath.Join(userConfig, "cache"))
	baseDirs.runtime = pathutil.EnvPath(envRuntimeDir, "/tmp")

	// Initialize non-standard directories.
	baseDirs.binHome = pathutil.EnvPath(envBinHome, filepath.Join(userNonPackaged, "bin"))

	baseDirs.applications = pathutil.Unique([]string{
		filepath.Join(userNonPackaged, "apps"),
		filepath.Join(userConfig, "apps"),
		"/boot/system/non-packaged/apps",
		"/boot/system/apps",
	})
	baseDirs.fonts = pathutil.Unique([]string{
		filepath.Join(userNonPackaged, "data", "fonts"),
		filepath.Join(userConfig, "data", "fonts"),
		"/boot/system/non-packaged/data/fonts",
		"/boot/system/data/fonts",
	})
}

func initUserDirs(home string) {
	UserDirs.Desktop = pathutil.EnvPath(userdirs.EnvDesktopDir, filepath.Join(home, "Desktop"))
	UserDirs.Download = pathutil.EnvPath(userdirs.EnvDownloadDir, filepath.Join(home, "Downloads"))
	UserDirs.Documents = pathutil.EnvPath(userdirs.EnvDocumentsDir, filepath.Join(home, "Documents"))
	UserDirs.Music = pathutil.EnvPath(userdirs.EnvMusicDir, filepath.Join(home, "Music"))
	UserDirs.Pictures = pathutil.EnvPath(userdirs.EnvPicturesDir, filepath.Join(home, "Pictures"))
	UserDirs.Videos = pathutil.EnvPath(userdirs.EnvVideosDir, filepath.Join(home, "Videos"))
	UserDirs.Templates = pathutil.EnvPath(userdirs.EnvTemplatesDir, filepath.Join(home, "Templates"))
	UserDirs.PublicShare = pathutil.EnvPath(userdirs.EnvPublicShareDir, filepath.Join(home, "Public"))
}
