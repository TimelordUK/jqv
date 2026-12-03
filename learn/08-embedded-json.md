# 8. JSON inside JSON: `fromjson`, `tojson`, `@base64d`

Messages often carry their body as a string: JSON encoded once more and put in a field,
sometimes base64 on top. jq sees only a string there, so nothing inside it can be reached.
`fromjson` reads the string as JSON. Put that back into the message with `+` or `|=`, and the
body appears as part of the object, with the rest of the message kept as it was (a trick
from work, owner 2026-12-03).

A small message first:

```json
{"id": 7, "kind": "broadcast", "payload": "{\"type\":\"PingRequest\",\"ns\":\"DEV-Admin\",\"seq\":2}"}
```

## The payload is only a string

```jq
.payload
```

```json output
"{\"type\":\"PingRequest\",\"ns\":\"DEV-Admin\",\"seq\":2}"
```

```jq
.payload | type
```

```json output
"string"
```

Asking it for a key fails, as a string has none:

```jq
.payload.type
```

```text error
jq: error (at <stdin>:1): Cannot index string with string ("type")
```

## `fromjson` reads it

```jq
.payload | fromjson
```

```json output
{
  "type": "PingRequest",
  "ns": "DEV-Admin",
  "seq": 2
}
```

```jq
.payload | fromjson | .type
```

```json output
"PingRequest"
```

## Keep the message, add the payload as JSON

`+` on two objects merges them, the right one's keys winning. So the whole message, plus a
new field holding the decoded body:

```jq
. + {payloadJson: (.payload | fromjson)}
```

```json output
{
  "id": 7,
  "kind": "broadcast",
  "payload": "{\"type\":\"PingRequest\",\"ns\":\"DEV-Admin\",\"seq\":2}",
  "payloadJson": {
    "type": "PingRequest",
    "ns": "DEV-Admin",
    "seq": 2
  }
}
```

Setting the field with `=` says the same thing, and reads as "this field is that":

```jq
.payloadJson = (.payload | fromjson)
```

```json output
{
  "id": 7,
  "kind": "broadcast",
  "payload": "{\"type\":\"PingRequest\",\"ns\":\"DEV-Admin\",\"seq\":2}",
  "payloadJson": {
    "type": "PingRequest",
    "ns": "DEV-Admin",
    "seq": 2
  }
}
```

The brackets round `.payload | fromjson` are for the reader. jq takes a pipe in an object's
value without them, but `{payloadJson: .payload | fromjson}` reads as if the pipe might take
the whole object.

## Or decode it in place

`|=` updates a field with a filter run on its own value. The message keeps its shape, and the
string becomes the object it held:

```jq
.payload |= fromjson
```

```json output
{
  "id": 7,
  "kind": "broadcast",
  "payload": {
    "type": "PingRequest",
    "ns": "DEV-Admin",
    "seq": 2
  }
}
```

Now paths go straight in:

```jq -c
.payload |= fromjson | .payload | {type, seq}
```

```json output
{"type":"PingRequest","seq":2}
```

## Back again: `tojson`

`tojson` writes a value as a JSON string, the other way round. Decode, change something
inside, encode again, and the message is as it was but for that one value:

```jq -c
.payload |= fromjson | .payload.seq += 1 | .payload |= tojson | .payload | fromjson
```

```json output
{"type":"PingRequest","ns":"DEV-Admin","seq":3}
```

The string itself can differ in one way. Real jq writes the keys in the order they came,
`{"type":…,"ns":…,"seq":3}`. gojq, which jqv runs, writes them sorted, `{"ns":…,"seq":3,
"type":…}`. It's the same JSON, but a string compared as text, or diffed, won't match.

## When it isn't JSON

Not every payload is JSON:

```json
{"id": 8, "payload": "plain text, not JSON"}
```

```jq
.payload | fromjson
```

```text error
jq: error (at <stdin>:1): Invalid numeric literal at line 1, column 6 (while parsing 'plain text, not JSON')
```

`fromjson?` gives nothing instead of failing, and `// .` falls back to the string, so the
same update is safe on any message:

```jq -c
.payload |= (fromjson? // .)
```

```json output
{"id":8,"payload":"plain text, not JSON"}
```

## A real message, base64 as well

Input: [devops-message.json](../testdata/devops-message.json)

A service bus message, sanitised. It carries the body twice, as `payload` (JSON in a string)
and as `payloadBase64`. `@base64d` decodes base64 to text, and `fromjson` reads that:

```jq -r
.payloadBase64 | @base64d | .[:60]
```

```text output
{"$id":"1","$type":"System.Collections.Generic.Dictionary`2[
```

```jq
.payloadBase64 | @base64d | fromjson | ."$nrbfTypeName"
```

```json output
"RequestMessage"
```

Both carry the same body:

```jq
(.payloadBase64 | @base64d | fromjson) == (.payload | fromjson)
```

```json output
true
```

The trick on the whole message, then into the decoded body by its .NET field names (keys
with `<`, `>` and `+` in them need quotes):

```jq
.payload |= fromjson | .payload."<Message>k__BackingField"."$nrbfTypeName"
```

```json output
"PingRequest"
```

```jq -c
.payload |= fromjson | {type, namespace, request: .payload."BusMessageBase+<RequestId>k__BackingField"}
```

```json output
{"type":"RequestMessage","namespace":"DEV-Admin","request":"ea21f8f1-6e81-493c-853c-e827589338de"}
```

This file already has a `payloadDecoded` field, made the same way:

```jq
.payloadDecoded == (.payload | fromjson)
```

```json output
true
```

## In jqv

The viewer (DESIGN §36) shows a payload decoded, `b` for base64 and `J` for JSON, but only
to look at: the output is unchanged. To make the decoded body part of the output, to filter
on it, pick from it or hand it on, the program has to say so with `.payload |= fromjson` or
`. + {payloadJson: (.payload | fromjson)}`. The tree could offer that where a string reads
as JSON, as a gesture that writes one of these lines.
