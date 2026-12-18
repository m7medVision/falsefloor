FROM caddy:2.11.9-builder AS builder

ARG CADDY_WAF_VERSION=v0.4.15

RUN xcaddy build \
        --with github.com/fabriziosalmi/caddy-waf@${CADDY_WAF_VERSION} \
    && cp "$(go env GOMODCACHE)/github.com/fabriziosalmi/caddy-waf@${CADDY_WAF_VERSION}/rules.json" /waf-rules.json

FROM caddy:2.11.9-alpine

COPY --from=builder /usr/bin/caddy /usr/bin/caddy
COPY --from=builder /waf-rules.json /etc/caddy/waf/rules.json
COPY Caddyfile /etc/caddy/Caddyfile
