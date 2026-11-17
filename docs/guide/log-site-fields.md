# Displaying sites in access logs

The structured access log viewer displays **Server Name** (`$server_name`, the
nginx server handling the request) and **Host** (`$host`, the requested host).
They are intentionally separate: an unknown Host can reach a default server.
The viewer never infers a site from the referer or a shared log filename.

## Enable site-aware JSON logs

Define this format inside the nginx `http` context:

```nginx
log_format nginx_ui_site escape=json
    '{"time_iso8601":"$time_iso8601",'
    '"remote_addr":"$remote_addr",'
    '"request":"$request",'
    '"status":"$status",'
    '"body_bytes_sent":"$body_bytes_sent",'
    '"http_referer":"$http_referer",'
    '"http_user_agent":"$http_user_agent",'
    '"request_time":"$request_time",'
    '"upstream_response_time":"$upstream_response_time",'
    '"host":"$host",'
    '"server_name":"$server_name"}';
```

Select the format on the access log in the server you want to monitor:

```nginx
access_log /var/log/nginx/access.log nginx_ui_site;
```

Validate with `nginx -t`, then reload nginx. Existing combined lines and new
JSON lines can coexist in a file. Only new JSON lines contain explicit site
metadata. Old combined lines display `-` for both site columns. Use `time_local`
instead of `time_iso8601` if necessary; its format must match the parser's time
layout. Numeric variables can be JSON numbers or strings, but quoting all nginx
variables also handles the `-` used for missing upstream measurements.

The structured viewer requires log indexing. Site fields are extracted from the
stored raw line when search hits are rendered, so existing indexes need no
format migration. Already stored JSON raw lines can expose their site metadata;
reindex old JSON logs if they were previously indexed without parsed status,
request or timestamp fields. Site sorting and dedicated site facets are not
introduced by this change; the search box can match the raw hostname text.

This setting is opt-in: Nginx UI does not rewrite any nginx configuration or
reload nginx automatically. Keep `escape=json` to encode client-controlled
headers safely. Behind a proxy, configure trusted real IP sources separately.

## Plugin compatibility

The existing `log.sink` protocol still classifies JSON lines as `raw`, rather
than mislabelling them `combined`. JSON-capable plugins can read `host` and
`server_name` from the raw JSON. Plugins subscribing only to `combined`, including
the initial Scan Guard plugin, need a separate JSON parsing update before using
this format. Keep a dedicated combined log for such plugins if necessary, and
limit their monitored paths to prevent duplicate counting.
