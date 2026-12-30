# Spotify 播放狀態

1. [NowPlayingDock](now-playing-dock.tsx) 分別請求曲目和裝置，使用 [nowPlayingSchema、deviceSchema](spotify-schema.ts) 驗證。只有 `songUrl` 非空才顯示播放欄。
2. [player](../../../internal/services/spotify.go) 需要 `SPOTIFY_CLIENT_ID`、`SPOTIFY_CLIENT_SECRET` 和 `SPOTIFY_REFRESH_TOKEN`，缺一就不連線。憑證齊全時先換取 access token，再查詢播放器。播放器回 204 或狀態碼大於 400 時，裝置回空陣列、曲目回 `null`。HTTP 400、網路失敗、權杖或使用欄位格式錯誤回 500。
3. [AvailableDevices](../../../internal/services/spotify.go) 依來源的 `type` 對照 `deviceInfo` 決定顯示型號與圖示，忽略來源裝置 ID。未識別的類型使用 `Unknown Device` 和 `device-unknown`。
4. [NowPlaying、trackInfo](../../../internal/services/spotify.go) 以 `item` 有無決定是否回傳曲目。`is_playing` 若存在須為布林值，但不單獨控制顯示。專輯封面取第一個寬度為 640 的圖片，寬度可為 `null`，沒有符合項目就省略封面。
