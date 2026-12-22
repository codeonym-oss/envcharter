"""Colors for specs and env files: ```env blocks, and included *.spec.env files."""

from pygments.lexer import RegexLexer, bygroups
from pygments.token import Comment, Keyword, Name, Operator, String, Whitespace


class EnvLexer(RegexLexer):
    name = "env"
    aliases = ["env"]

    tokens = {
        "root": [
            (r"(\s*#\s*)(@env(?:-file)?)(?=\s|$)", bygroups(Comment, Keyword), "directives"),
            (r"\s*#.*", Comment),
            (r"([A-Za-z_][A-Za-z0-9_]*)(=)", bygroups(Name.Variable, Operator), "value"),
            (r"\s+", Whitespace),
            (r".", String),
        ],
        "directives": [
            (r"\n", Whitespace, "#pop"),
            (r"([^\s=]+)(=)([^\s]*)", bygroups(Name.Attribute, Operator, String)),
            (r"[^\s=]+", Name.Attribute),
            (r"[ \t]+", Whitespace),
        ],
        "value": [
            (r"\n", Whitespace, "#pop"),
            (r"<CHANGE_ME(:[^>]*)?>", Name.Constant),
            (r"[^<\n]+|<", String),
        ],
    }


def setup(app):
    app.add_lexer("env", EnvLexer)
    return {"parallel_read_safe": True}
