"""Sphinx configuration: MyST pages, Shibuya theme."""

import os
import sys
from pathlib import Path

project = "envcharter"
author = "codeonym-oss"
copyright = "codeonym-oss — MIT License"
release = (Path(__file__).parent.parent / "VERSION").read_text().strip()
version = ".".join(release.split(".")[:2])

sys.path.insert(0, str(Path(__file__).parent / "_ext"))
extensions = ["myst_parser", "sphinx_design", "envcharter_lexer"]
# examples/ holds the specs shown in these docs, and tapes/ the source of the demo: not pages.
exclude_patterns = ["_build", "examples", "tapes"]

# Pages: Markdown, with ```{directive} blocks and `#heading` anchors for links.
myst_enable_extensions = ["colon_fence", "deflist"]
myst_heading_anchors = 3

html_theme = "shibuya"
html_title = "envcharter"
html_static_path = ["_static"]
html_favicon = "_static/mark.svg"
# Read the Docs serves each version under /en/<version>/ and passes its URL in; the fallback is
# `stable`, so a local build never points canonical links at a path that 404s.
html_baseurl = os.environ.get(
    "READTHEDOCS_CANONICAL_URL", "https://docs.codeonym.work/projects/envcharter/en/stable/"
)
html_context = {
    "source_type": "github",
    "source_user": "codeonym-oss",
    "source_repo": "envcharter",
    "source_version": "main",
    "source_docs_path": "/docs/",
}
html_theme_options = {
    "accent_color": "violet",
    "light_logo": "_static/logo-light.svg",
    "dark_logo": "_static/logo-dark.svg",
    "og_image_url": f"{html_baseurl}_static/social-card.png",
    "github_url": "https://github.com/codeonym-oss/envcharter",
    "nav_links": [
        {"title": "Quickstart", "url": "getting-started/quickstart"},
        {"title": "Directives", "url": "reference/directives"},
        {"title": "Findings", "url": "reference/findings"},
        {
            "title": "VS Code",
            "url": "https://marketplace.visualstudio.com/items?itemName=codeonym-oss.envcharter",
            "external": True,
        },
        {
            "title": "JetBrains",
            "url": "https://plugins.jetbrains.com/plugin/37594-envcharter",
            "external": True,
        },
    ],
}
