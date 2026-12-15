//! `#[derive(Describe)]` writes `fn describe(&self)`, which calls `name()` on each field. The tokens of a call carry the span of
//! the field (`resolved_at` keeps the place of the field and takes the hygiene of the expansion), as the derives of `thiserror` do.
use proc_macro::{Delimiter, Group, Span, TokenStream, TokenTree};
use std::str::FromStr;

fn respan(ts: TokenStream, span: Span) -> TokenStream {
    ts.into_iter()
        .map(|mut t| {
            if let TokenTree::Group(g) = &t {
                let mut ng = Group::new(g.delimiter(), respan(g.stream(), span));
                ng.set_span(span);
                t = TokenTree::Group(ng);
            } else {
                t.set_span(span);
            }
            t
        })
        .collect()
}

#[proc_macro_derive(Describe)]
pub fn describe(input: TokenStream) -> TokenStream {
    let toks: Vec<TokenTree> = input.into_iter().collect();
    let mut type_name = String::new();
    let mut fields: Vec<(String, Span)> = Vec::new();
    for (i, t) in toks.iter().enumerate() {
        match t {
            TokenTree::Ident(id) if id.to_string() == "struct" => {
                if let Some(TokenTree::Ident(n)) = toks.get(i + 1) {
                    type_name = n.to_string();
                }
            }
            TokenTree::Group(g) if g.delimiter() == Delimiter::Brace => {
                let inner: Vec<TokenTree> = g.stream().into_iter().collect();
                for (j, f) in inner.iter().enumerate() {
                    if let (TokenTree::Ident(id), Some(TokenTree::Punct(p))) = (f, inner.get(j + 1)) {
                        if p.as_char() == ':' && (j == 0 || matches!(&inner[j - 1], TokenTree::Punct(q) if q.as_char() == ',')) {
                            fields.push((id.to_string(), id.span()));
                        }
                    }
                }
            }
            _ => {}
        }
    }
    let mut body = TokenStream::from_str("let mut s = String::new();").unwrap();
    for (name, span) in &fields {
        let call = TokenStream::from_str(&format!("s.push_str(&self.{name}.name());")).unwrap();
        body.extend(respan(call, span.resolved_at(Span::call_site())));
    }
    body.extend(TokenStream::from_str("s").unwrap());
    let mut method = TokenStream::from_str("fn describe(&self) -> String").unwrap();
    method.extend([TokenTree::Group(Group::new(Delimiter::Brace, body))]);
    let mut out = TokenStream::from_str(&format!("impl {type_name}")).unwrap();
    out.extend([TokenTree::Group(Group::new(Delimiter::Brace, method))]);
    out
}
