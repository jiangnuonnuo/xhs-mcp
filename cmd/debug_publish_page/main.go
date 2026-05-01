package main

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/hekaixin66-sketch/xiaohongshuritter/browser"
	"github.com/sirupsen/logrus"
)

const publishURL = "https://creator.xiaohongshu.com/publish/publish?source=official"

type debugPayload struct {
	URL        string `json:"url"`
	CapturedAt string `json:"captured_at"`
	TabInfo    any    `json:"tab_info"`
	EditorInfo any    `json:"editor_info"`
}

func main() {
	var (
		binPath    string
		cookiePath string
		headless   bool
		imagePath  string
	)

	flag.StringVar(&binPath, "bin", "", "浏览器二进制路径")
	flag.StringVar(&cookiePath, "cookie", "", "cookie 文件路径")
	flag.BoolVar(&headless, "headless", true, "是否无头模式")
	flag.StringVar(&imagePath, "image", "", "可选，本地图片路径；如果提供则自动切到图文并上传后抓取")
	flag.Parse()

	outDir := filepath.Join("debug", "publish-inspect")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		logrus.Fatalf("创建调试目录失败: %v", err)
	}

	b := browser.NewBrowser(headless, browser.WithBinPath(binPath), browser.WithCookiePath(cookiePath))
	defer b.Close()

	page := b.NewPage().Timeout(180 * time.Second)
	defer page.Close()

	if err := page.Navigate(publishURL); err != nil {
		logrus.Fatalf("打开发布页失败: %v", err)
	}
	if err := page.WaitLoad(); err != nil {
		logrus.Warnf("WaitLoad 失败: %v", err)
	}
	time.Sleep(2 * time.Second)
	if err := page.WaitDOMStable(time.Second, 0.1); err != nil {
		logrus.Warnf("WaitDOMStable 失败: %v", err)
	}
	time.Sleep(2 * time.Second)

	if imagePath != "" {
		if err := clickImageTab(page); err != nil {
			logrus.Warnf("切换上传图文失败: %v", err)
		} else {
			time.Sleep(2 * time.Second)
			if err := uploadDebugImage(page, imagePath); err != nil {
				logrus.Warnf("调试上传图片失败: %v", err)
			} else {
				time.Sleep(8 * time.Second)
			}
		}
	}

	timestamp := time.Now().Format("20060102-150405")
	htmlPath := filepath.Join(outDir, "publish-page-"+timestamp+".html")
	pngPath := filepath.Join(outDir, "publish-page-"+timestamp+".png")
	jsonPath := filepath.Join(outDir, "publish-page-"+timestamp+".json")

	html, err := page.HTML()
	if err != nil {
		logrus.Fatalf("导出 HTML 失败: %v", err)
	}
	if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
		logrus.Fatalf("写入 HTML 失败: %v", err)
	}

	page.MustScreenshot(pngPath)

	tabInfo := page.MustEval(`() => {
		const normalize = (s) => (s || '').replace(/\s+/g, '').trim();
		const candidates = Array.from(document.querySelectorAll("div.creator-tab, [class*='creator-tab'], [role='tab'], button"));
		return candidates
		  .map((el) => {
			const rect = el.getBoundingClientRect();
			const text = normalize(el.innerText || el.textContent || '');
			if (!text.includes('上传图文') && !text.includes('图文')) return null;
			const x = rect.left + rect.width / 2;
			const y = rect.top + rect.height / 2;
			const top = document.elementFromPoint(x, y);
			const topHtml = top ? top.outerHTML.slice(0, 500) : '';
			return {
			  tag: el.tagName,
			  className: el.className,
			  id: el.id,
			  text,
			  rect: {
				left: rect.left,
				top: rect.top,
				width: rect.width,
				height: rect.height
			  },
			  visible: !!(rect.width && rect.height),
			  topTag: top ? top.tagName : '',
			  topClassName: top ? top.className : '',
			  topId: top ? top.id : '',
			  blocked: !(top === el || el.contains(top)),
			  topHtml
			};
		  })
		  .filter(Boolean);
	}`).Val()

	payload := debugPayload{
		URL:        publishURL,
		CapturedAt: time.Now().Format(time.RFC3339),
		TabInfo: map[string]any{
			"tabs": tabInfo,
			"upload_state": page.MustEval(`() => {
				const selectors = {
					imgPreviewPr: document.querySelectorAll('.img-preview-area .pr').length,
					imgPreviewArea: document.querySelectorAll('.img-preview-area').length,
					previewImages: document.querySelectorAll('.img-preview-area img, [class*="preview"] img').length,
					fileInputs: document.querySelectorAll('input[type="file"]').length,
					uploadInputs: document.querySelectorAll('.upload-input').length,
					videoUploadButton: !!Array.from(document.querySelectorAll('button, span, div')).find(el => (el.innerText || '').includes('上传视频')),
					imageUploadButton: !!Array.from(document.querySelectorAll('button, span, div')).find(el => (el.innerText || '').includes('上传图文'))
				};
				return selectors;
			}`).Val(),
		},
		EditorInfo: page.MustEval(`() => {
			const visible = (el) => {
				if (!el) return false;
				const rect = el.getBoundingClientRect();
				const style = window.getComputedStyle(el);
				return rect.width > 0 && rect.height > 0 && style.visibility !== 'hidden' && style.display !== 'none';
			};
			const normalize = (s) => (s || '').replace(/\s+/g, ' ').trim();
			const summarize = (el) => {
				if (!el) return null;
				const rect = el.getBoundingClientRect();
				return {
					tag: el.tagName,
					id: el.id || '',
					className: el.className || '',
					type: el.getAttribute('type') || '',
					role: el.getAttribute('role') || '',
					placeholder: el.getAttribute('placeholder') || '',
					dataPlaceholder: el.getAttribute('data-placeholder') || '',
					ariaLabel: el.getAttribute('aria-label') || '',
					contenteditable: el.getAttribute('contenteditable') || '',
					text: normalize(el.innerText || el.textContent || '').slice(0, 120),
					visible: visible(el),
					rect: {
						left: Math.round(rect.left),
						top: Math.round(rect.top),
						width: Math.round(rect.width),
						height: Math.round(rect.height),
					},
					html: (el.outerHTML || '').slice(0, 500),
				};
			};
			const pick = (selector) => Array.from(document.querySelectorAll(selector)).map(summarize);
			const pickByText = (selector, text) => Array.from(document.querySelectorAll(selector))
				.filter((el) => normalize(el.innerText || el.textContent || '').includes(text))
				.map(summarize);
			const titleHints = Array.from(document.querySelectorAll('input, textarea, div, p, span'))
				.filter((el) => {
					const text = normalize(el.innerText || el.textContent || '');
					const placeholder = normalize(el.getAttribute('placeholder') || '');
					const dataPlaceholder = normalize(el.getAttribute('data-placeholder') || '');
					return text.includes('填写标题会有更多赞哦') ||
						placeholder.includes('填写标题会有更多赞哦') ||
						dataPlaceholder.includes('填写标题会有更多赞哦');
				})
				.slice(0, 12)
				.map((el) => {
					const parent = el.closest('div, form, section');
					return {
						self: summarize(el),
						parent: summarize(parent),
					};
				});
			const contentHints = Array.from(document.querySelectorAll('[data-placeholder], textarea, div, p'))
				.filter((el) => {
					const text = normalize(el.innerText || el.textContent || '');
					const placeholder = normalize(el.getAttribute('placeholder') || '');
					const dataPlaceholder = normalize(el.getAttribute('data-placeholder') || '');
					return text.includes('输入正文描述') ||
						placeholder.includes('输入正文描述') ||
						dataPlaceholder.includes('输入正文描述');
				})
				.slice(0, 12)
				.map((el) => {
					const parent = el.closest('div, form, section');
					return {
						self: summarize(el),
						parent: summarize(parent),
					};
				});
			return {
				inputs: pick('input'),
				textareas: pick('textarea'),
				contenteditables: pick('[contenteditable="true"], [contenteditable=""], [role="textbox"]'),
				qlEditors: pick('.ql-editor'),
				titleHints,
				contentHints,
				titleTextMatches: pickByText('div, p, span', '填写标题会有更多赞哦'),
				contentTextMatches: pickByText('div, p, span', '输入正文描述'),
				publishButtons: pickByText('button, div, span', '发布'),
				leaveButtons: pickByText('button, div, span', '暂存离开'),
				smartTitleButtons: pickByText('button, div, span', '智能标题'),
			};
		}`).Val(),
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		logrus.Fatalf("序列化调试信息失败: %v", err)
	}
	if err := os.WriteFile(jsonPath, data, 0o644); err != nil {
		logrus.Fatalf("写入调试 JSON 失败: %v", err)
	}

	logrus.Infof("调试快照已生成: %s", htmlPath)
	logrus.Infof("调试截图已生成: %s", pngPath)
	logrus.Infof("调试 JSON 已生成: %s", jsonPath)
}

func clickImageTab(page *rod.Page) error {
	result := page.MustEval(`() => {
		const normalize = (s) => (s || '').replace(/\s+/g, '').trim();
		const candidates = Array.from(document.querySelectorAll("div.creator-tab, [class*='creator-tab'], [role='tab'], button, span"));
		const target = candidates.find(el => normalize(el.innerText || el.textContent || '').includes('上传图文'));
		if (!target) return { ok: false, reason: 'tab_not_found' };
		target.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, cancelable: true, composed: true }));
		target.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true, composed: true }));
		target.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, cancelable: true, composed: true }));
		target.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, composed: true }));
		if (typeof target.click === 'function') target.click();
		return { ok: true };
	}`).Val()

	data, _ := json.Marshal(result)
	if strings.Contains(string(data), `"ok":false`) {
		return os.ErrNotExist
	}
	return nil
}

func uploadDebugImage(page *rod.Page, imagePath string) error {
	if _, err := os.Stat(imagePath); err != nil {
		return err
	}

	input, err := page.Element(".upload-input")
	if err != nil || input == nil {
		input, err = page.Element("input[type='file']")
		if err != nil {
			return err
		}
	}
	return input.SetFiles([]string{imagePath})
}
