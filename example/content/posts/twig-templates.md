---
title: Why Twig Templates?
date: 2026-08-02
---
Go's `html/template` is powerful but verbose for content-heavy sites.
Twig's syntax reads closer to the templates you'd write in Jinja or
Django: `{% extends %}` and `{% block %}` for page layout inheritance,
`{% use %}` for pulling in reusable block fragments, and `{% macro %}` /
`{% import %}` for reusable snippets like this one.
