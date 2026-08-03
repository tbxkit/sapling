---
title: Why Twig Templates?
date: 2026-08-02
---
Go's `html/template` is powerful but verbose for content-heavy sites.
Twig's syntax reads closer to the templates you'd write in Jinja or
Django: `{% extends %}` and `{% block %}` for page layout inheritance,
`{% use %}` for pulling in reusable block fragments, and `{% macro %}` /
`{% import %}` for reusable snippets like this one.

A layout only has to define the parts that change:

```twig
{% extends "_base.twig" %}

{% block content %}
  <h1>{{ page.Title }}</h1>
  {{ page.Content }}
{% endblock %}
```

Code blocks like the one above are syntax-highlighted at build time with
[Chroma](https://github.com/alecthomas/chroma), the same highlighter Hugo
uses.
