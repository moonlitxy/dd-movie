package source

import "github.com/moonlitxy/dd-movie/internal/domain"

type classicFilm struct {
	Media    domain.Media
	Duration int
	Stream   string
	Protocol string
}

var classicFilms = []classicFilm{
	{
		Media: domain.Media{
			ID:        "peertube:classic:nosferatu",
			Title:     "Nosferatu",
			Subtitle:  "诺斯费拉图 · 1922 · 公版经典 · 61 分钟",
			Score:     "公版",
			Badge:     "公版经典",
			PosterURL: "https://videos.domainepublic.net/lazy-static/thumbnails/57ef5dab-0ee2-452b-aa08-454e5e3d59d8.jpg",
			Overview:  "吸血鬼伯爵迁入小镇，带来瘟疫与恐惧。",
			Fast:      true,
		},
		Duration: 3636,
		Stream:   "https://videos.domainepublic.net/static/streaming-playlists/hls/6ac815ef-9b78-4f66-a515-c07c2700bc4a/808d9bfb-6a10-4736-b2b7-a7b7c9a9055a-360.m3u8",
		Protocol: "hls",
	},
	{
		Media: domain.Media{
			ID:        "peertube:classic:sherlock-jr",
			Title:     "Sherlock Jr.",
			Subtitle:  "福尔摩斯二世 · 1924 · 公版经典 · 45 分钟",
			Score:     "公版",
			Badge:     "公版经典",
			PosterURL: "https://videos.domainepublic.net/lazy-static/thumbnails/4762b39d-9ada-404a-9906-0d56fa673699.jpg",
			Overview:  "放映员在梦中化身侦探，走进银幕破案。",
			Fast:      true,
		},
		Duration: 2684,
		Stream:   "https://videos.domainepublic.net/static/streaming-playlists/hls/c24d8114-db3a-48de-8640-b43ef766e2fd/20aa3749-490d-4e55-9173-78156a3920cf-360.m3u8",
		Protocol: "hls",
	},
	{
		Media: domain.Media{
			ID:        "peertube:classic:potemkin",
			Title:     "Battleship Potemkin",
			Subtitle:  "战舰波将金号 · 1925 · 公版经典 · 64 分钟",
			Score:     "公版",
			Badge:     "公版经典",
			PosterURL: "https://videos.domainepublic.net/lazy-static/thumbnails/08139432-8f64-4e0d-96da-c12a1b62b64b.jpg",
			Overview:  "水兵起义与敖德萨阶梯，蒙太奇电影的里程碑。",
			Fast:      true,
		},
		Duration: 3848,
		Stream:   "https://videos.domainepublic.net/static/streaming-playlists/hls/2ee40f94-9ef1-4925-8f1a-7683aae95fe6/4932e17f-cf99-45d5-a068-fef3d0fa18a7-360.m3u8",
		Protocol: "hls",
	},
	{
		Media: domain.Media{
			ID:        "peertube:classic:steamboat-willie",
			Title:     "Steamboat Willie",
			Subtitle:  "汽船威利 · 1928 · 公版经典 · 8 分钟",
			Score:     "公版",
			Badge:     "公版经典",
			PosterURL: "https://videos.domainepublic.net/lazy-static/thumbnails/6b893fbe-1fe5-4778-b120-d662dc8ccc43.jpg",
			Overview:  "米奇在蒸汽船上的一连串恶作剧。",
			Fast:      true,
		},
		Duration: 466,
		Stream:   "https://videos.domainepublic.net/static/streaming-playlists/hls/b8a1d4f6-a96a-430a-88b7-a80c58d371a9/83b3795f-a3f2-43eb-9886-cb5dccf07622-360.m3u8",
		Protocol: "hls",
	},
	{
		Media: domain.Media{
			ID:        "peertube:classic:trip-to-the-moon",
			Title:     "A Trip to the Moon",
			Subtitle:  "月球旅行记 · 1902 · 公版经典 · 13 分钟",
			Score:     "公版",
			Badge:     "公版经典",
			PosterURL: "https://videos.domainepublic.net/lazy-static/thumbnails/b6736caf-94ef-4733-825c-12b73cf98aee.jpg",
			Overview:  "梅里爱把人类送上月球，开启科幻电影。",
			Fast:      true,
		},
		Duration: 772,
		Stream:   "https://videos.domainepublic.net/static/streaming-playlists/hls/5263c8c8-3432-4614-9db4-a2778dffb5af/77241fc4-9313-4d71-8f43-92a3e2ea81b2-360.m3u8",
		Protocol: "hls",
	},
	{
		Media: domain.Media{
			ID:        "peertube:classic:the-kid",
			Title:     "The Kid",
			Subtitle:  "寻子遇仙记 · 1921 · 公版经典 · 53 分钟",
			Score:     "公版",
			Badge:     "公版经典",
			PosterURL: "https://videos.domainepublic.net/lazy-static/thumbnails/51bf4af6-cb04-4c89-8ac0-e9a51596f267.jpg",
			Overview:  "流浪汉与弃婴相依为命，笑中带泪。",
			Fast:      true,
		},
		Duration: 3163,
		Stream:   "https://videos.domainepublic.net/static/streaming-playlists/hls/c35a8746-c169-4ae0-a20c-7600f2525620/cc23f370-e1b5-40da-87ff-67ba1ad61e7a-360.m3u8",
		Protocol: "hls",
	},
	{
		Media: domain.Media{
			ID:        "peertube:classic:little-shop",
			Title:     "The Little Shop of Horrors",
			Subtitle:  "恐怖小店 · 1960 · 公版经典 · 72 分钟",
			Score:     "公版",
			Badge:     "公版经典",
			PosterURL: "https://videos.domainepublic.net/lazy-static/thumbnails/8d0c8b77-ca17-4ad2-99bc-adf6283f9b02.jpg",
			Overview:  "花店店员养出一株吃人的怪花。",
			Fast:      true,
		},
		Duration: 4318,
		Stream:   "https://videos.domainepublic.net/static/streaming-playlists/hls/71964f79-3c3e-4ced-9457-aa7b271e0f5f/217de0e2-d5b6-4a38-923f-eba63cd35f55-360.m3u8",
		Protocol: "hls",
	},
	{
		Media: domain.Media{
			ID:        "peertube:classic:night-living-dead",
			Title:     "Night of the Living Dead",
			Subtitle:  "活死人之夜 · 1968 · 公版经典 · 96 分钟",
			Score:     "公版",
			Badge:     "公版经典",
			PosterURL: "https://videos.domainepublic.net/lazy-static/thumbnails/1313cbd9-5442-4f78-838a-e4b9d2f29a53.jpg",
			Overview:  "一群陌生人被困农舍，对抗复活的死者。",
			Fast:      true,
		},
		Duration: 5738,
		Stream:   "https://videos.domainepublic.net/static/streaming-playlists/hls/89912602-c92a-40cb-b885-5e0e259889ff/e7a9993f-f6d0-4da2-b617-54dab809ac78-360.m3u8",
		Protocol: "hls",
	},
}

func classicByID(id string) (classicFilm, bool) {
	for _, film := range classicFilms {
		if film.Media.ID == id {
			return film, true
		}
	}
	return classicFilm{}, false
}

func classicMedia() []domain.Media {
	out := make([]domain.Media, 0, len(classicFilms))
	for _, film := range classicFilms {
		out = append(out, film.Media)
	}
	return out
}
