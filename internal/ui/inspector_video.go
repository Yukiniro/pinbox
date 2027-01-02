package ui

import (
	"os"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	myui "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"

	"github.com/Yukiniro/pinbox/internal/library"
)

const inspectorVideoError = "无法播放这段视频。"

func inspectorVideo(sess *Session, a library.Asset) {
	myui.Column().
		Label("inspector-video").
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).
		Children(func() {
			if msg := sess.InspectorVideoErr.Get(); msg != "" {
				myui.Text(msg).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3), s.Padding(8))
				return
			}
			p := sess.videoPlayer
			if p == nil {
				myui.Text("正在打开视频…").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				return
			}
			if err := p.Err(); err != nil {
				sess.InspectorVideoErr.Set(inspectorVideoError)
				myui.Text(inspectorVideoError).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(3), s.Padding(8))
				return
			}
			myui.Video(p).Fit(myui.Contain).Label("inspector-video-player").Style(s.Width(s.Fill), s.Height(s.Fill))
			myui.Text(func() string { return inspectorVideoCaption(sess, a) }).
				Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
		})
}

func (s *Session) openInspectorVideo(a library.Asset) {
	s.releaseInspectorVideo()
	if s == nil {
		return
	}
	lib := s.Library()
	if lib == nil || a.RelPath == "" {
		s.InspectorVideoErr.Set("找不到这段视频文件。")
		return
	}
	abs, err := lib.AbsPath(a.RelPath)
	if err != nil {
		s.InspectorVideoErr.Set("找不到这段视频文件。")
		return
	}
	if _, err := os.Stat(abs); err != nil {
		s.InspectorVideoErr.Set("找不到这段视频文件。")
		return
	}
	if _, _, _, err := library.ProbeVideo(abs); err != nil {
		s.InspectorVideoErr.Set(inspectorVideoError)
		return
	}
	player, err := video.Open(filepath.Clean(abs))
	if err != nil || player == nil {
		s.InspectorVideoErr.Set(inspectorVideoError)
		return
	}
	s.mu.Lock()
	s.videoPlayer = player
	s.mu.Unlock()
	s.InspectorVideoErr.Set("")
}

func (s *Session) releaseInspectorVideo() {
	if s == nil {
		return
	}
	s.mu.Lock()
	player := s.videoPlayer
	s.videoPlayer = nil
	s.mu.Unlock()
	if player != nil {
		player.Close()
	}
}

func (s *Session) inspectorVideoActive() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.videoPlayer != nil
}
