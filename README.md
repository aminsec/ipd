# IP-Details

Install:

```
go install -v github.com/aminsec/ipd@latest
```

Sample usage:
```
echo 8.8.8.8 | ipd -json | jq
```

Result: 
```
{
  "ip": "8.8.8.8",
  "ptr": "dns.google",
  "announced": true,
  "asns": [
    {
      "asn": 15169,
      "holder": "GOOGLE"
    }
  ],
  "prefix": "8.8.8.0/24",
  "description": "LVLT-GOOGL-1-8-8-8"
}
```
