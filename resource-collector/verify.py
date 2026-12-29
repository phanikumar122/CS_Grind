#!/usr/bin/env python3
"""Check curated public destinations and write an auditable publication manifest.
No search result links, guessed video titles, paid APIs or full article copies.
Run from repository root: python3 resource-collector/verify.py
"""
import argparse, concurrent.futures, datetime, html, json, pathlib, re, threading, time
import urllib.error, urllib.parse, urllib.request
from catalogue import RESOURCES
ROOT=pathlib.Path(__file__).resolve().parents[1]
CACHE=ROOT/'resource-collector/data/checks.json'
HEADERS={'User-Agent':'CSGrindYear-ResourceVerifier/1.0 (+public learning links; metadata only)','Accept':'text/html,application/json;q=0.9'}
# A small amount of public metadata is enough to establish the destination.
# HTML bodies are never committed.
def title_of(body):
 m=re.search(r'<title[^>]*>(.*?)</title>',body,re.I|re.S)
 return html.unescape(re.sub(r'\s+',' ',re.sub('<[^>]+>',' ',m.group(1)))).strip() if m else ''

def check(item):
 key,data=item;url=data['url'];checked=datetime.datetime.now(datetime.timezone.utc).isoformat()
 result={'key':key,'url':url,'checked_at':checked}
 target=url
 if data['kind']=='video':target='https://www.youtube.com/oembed?'+urllib.parse.urlencode({'url':url,'format':'json'})
 try:
  with urllib.request.urlopen(urllib.request.Request(target,headers=HEADERS),timeout=25) as r:
   body=r.read(2_000_000).decode('utf-8','replace');result.update(status=r.status,final_url=r.url)
   if data['kind']=='video':
    info=json.loads(body);result.update(title=info.get('title',''),author=info.get('author_name',''),verification='youtube_oembed')
   else:result.update(title=title_of(body),verification='http_content')
   t=result.get('title','').lower()
   if not t or re.search(r'(^404|page not found|404 not found|references-details-empty|just a moment|access denied|robot check|attention required)',t):
    result.update(ok=False,reason='missing title, soft 404, or access challenge')
   else:result['ok']=r.status==200
 except urllib.error.HTTPError as e:result.update(ok=False,status=e.code,reason='HTTP '+str(e.code))
 except Exception as e:result.update(ok=False,reason=type(e).__name__+': '+str(e)[:160])
 return key,result

def main():
 parser=argparse.ArgumentParser();parser.add_argument('--retry-failed',action='store_true');parser.add_argument('--keys',nargs='*');args=parser.parse_args()
 cache=json.loads(CACHE.read_text()) if CACHE.exists() else {}
 items=[(k,v) for k,v in RESOURCES.items() if (not args.keys or k in args.keys) and (not args.retry_failed or not cache.get(k,{}).get('ok'))]
 print('Checking',len(items),'public URLs',flush=True)
 with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
  for key,result in pool.map(check,items):
   cache[key]=result
   print(('OK  ' if result.get('ok') else 'FAIL'),key,result.get('status',''),result.get('title',result.get('reason',''))[:135],flush=True)
 CACHE.parent.mkdir(parents=True,exist_ok=True);CACHE.write_text(json.dumps(cache,indent=2,ensure_ascii=False)+'\n')
 print('Pass:',sum(v.get('ok',False) for k,v in cache.items() if k in RESOURCES),'/',len(RESOURCES),flush=True)
if __name__=='__main__':main()
