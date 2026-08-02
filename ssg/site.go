package ssg

import "sort"

// Site is the whole parsed content tree passed into every template
// render as `site`.
type Site struct {
	Config *Config

	// AllPages includes every page: home, section indexes, and leaf pages.
	AllPages []*Page

	// Pages holds only leaf ("page" kind) pages, sorted newest-first.
	Pages []*Page

	// Sections maps a top-level content section name to its leaf pages,
	// sorted newest-first.
	Sections map[string][]*Page

	Home *Page
}

func (s *Site) Title() string   { return s.Config.Title }
func (s *Site) BaseURL() string { return s.Config.BaseURL }

func buildSite(cfg *Config, pages []*Page) *Site {
	site := &Site{
		Config:   cfg,
		AllPages: pages,
		Sections: map[string][]*Page{},
	}
	for _, p := range pages {
		switch p.Kind {
		case "home":
			site.Home = p
		case "page":
			site.Pages = append(site.Pages, p)
			if p.Section != "" {
				site.Sections[p.Section] = append(site.Sections[p.Section], p)
			}
		}
	}
	byNewest := func(list []*Page) {
		sort.SliceStable(list, func(i, j int) bool {
			if !list[i].Date.Equal(list[j].Date) {
				return list[i].Date.After(list[j].Date)
			}
			return list[i].Weight < list[j].Weight
		})
	}
	byNewest(site.Pages)
	for _, list := range site.Sections {
		byNewest(list)
	}
	if site.Home == nil {
		site.Home = &Page{Kind: "home", URLPath: "/", Title: cfg.Title}
		site.AllPages = append(site.AllPages, site.Home)
	}
	return site
}
