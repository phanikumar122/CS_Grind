#!/usr/bin/env python3
"""Publish only checked metadata and explicit curriculum bindings.
Usage: python3 resource-collector/build.py --curriculum private/curriculum-resource-map.json
Export query for the curriculum is documented in README.md. No private/user data is used.
"""
import argparse,datetime,json,pathlib,re,sys,urllib.parse
from catalogue import RESOURCES,TOPICS,SUBTOPIC_RULES
ROOT=pathlib.Path(__file__).resolve().parents[1]
PROVIDERS={
 'docs.oracle.com':'Oracle Java','dev.java':'dev.java','git-scm.com':'Git',
 'www.postgresql.org':'PostgreSQL','developer.mozilla.org':'MDN Web Docs',
 'spring.io':'Spring','docs.spring.io':'Spring','www.typescriptlang.org':'TypeScript',
 'react.dev':'React','reactrouter.com':'React Router','testing-library.com':'Testing Library',
 'nextjs.org':'Next.js','docs.docker.com':'Docker','docs.github.com':'GitHub Docs',
 'docs.aws.amazon.com':'AWS','aws.amazon.com':'AWS Builders Library',
 'docs.nginx.com':'NGINX','redis.io':'Redis','kafka.apache.org':'Apache Kafka',
 'www.rabbitmq.com':'RabbitMQ','kubernetes.io':'Kubernetes',
 'developer.hashicorp.com':'HashiCorp','opentelemetry.io':'OpenTelemetry',
 'sre.google':'Google SRE','docs.junit.org':'JUnit','maven.apache.org':'Apache Maven',
 'spec.openapis.org':'OpenAPI Initiative','owasp.org':'OWASP','cheatsheetseries.owasp.org':'OWASP',
 'github.com':'GitHub project documentation','microservices.io':'Microservices.io',
 'refactoring.guru':'Refactoring.Guru','ubuntu.com':'Ubuntu',
 'huggingface.co':'Hugging Face','docs.anthropic.com':'Anthropic','www.anthropic.com':'Anthropic',
 'platform.openai.com':'OpenAI','developers.openai.com':'OpenAI',
 'modelcontextprotocol.io':'Model Context Protocol','openai.github.io':'OpenAI Agents SDK',
 'docs.langchain.com':'LangChain','qdrant.tech':'Qdrant','docs.ragas.io':'Ragas',
 'genai.owasp.org':'OWASP GenAI',
}
def main():
 parser=argparse.ArgumentParser();parser.add_argument('--curriculum',required=True);args=parser.parse_args()
 curriculum=json.loads(pathlib.Path(args.curriculum).read_text());checks=json.loads((ROOT/'resource-collector/data/checks.json').read_text())
 topicset={r['subject']+':'+r['topic'] for r in curriculum}
 if topicset!=set(TOPICS):raise ValueError('topic mismatch: '+str(topicset.symmetric_difference(TOPICS)))
 valid={k for k,v in checks.items() if v.get('ok') and k in RESOURCES and v['url']==RESOURCES[k]['url']}
 bindings=[];used=set();missing=[]
 for full,keys in TOPICS.items():
  subject,topic=full.split(':',1);keys=list(dict.fromkeys(k for k in keys if k in valid))
  if len(keys)<2:missing.append(full)
  bindings.append(dict(subject=subject,topic=topic,resources=keys));used.update(keys)
 exact=0
 for row in curriculum:
  keys=[]
  for subject,pattern,resources in SUBTOPIC_RULES:
   if row['subject']==subject and re.search(pattern,row['subtopic_title'],re.I):keys.extend(k for k in resources.split() if k in valid)
  keys=list(dict.fromkeys(keys))
  if keys:
   bindings.append(dict(subject=row['subject'],topic=row['topic'],subtopic=row['subtopic'],resources=keys));used.update(keys);exact+=1
 if missing:raise ValueError('insufficient topic coverage: '+str(missing))
 resources=[];destinations={};aliases={}
 for key in sorted(used):
  r=RESOURCES[key];check=checks[key];url=r['url']
  # Identical URLs remain one canonical resource and can have many bindings.
  if url in destinations:aliases[key]=destinations[url];continue
  destinations[url]=key
  provider=PROVIDERS.get(urllib.parse.urlparse(url).hostname,r['provider'])
  title=check['title'] if r['kind']=='video' else r['label']
  resources.append(dict(key=key,title=title,url=url,provider=provider,kind=r['kind'],author=check.get('author',''),note=r.get('note',''),description=r['label'],checked_at=check['checked_at'],verification=check['verification'],source_title=check['title']))
 for b in bindings:b['resources']=list(dict.fromkeys(aliases.get(k,k) for k in b['resources']))
 catalogue=dict(version=1,resources=resources,bindings=bindings)
 target=ROOT/'backend/internal/resourcecatalogue/catalogue.json';target.write_text(json.dumps(catalogue,indent=2,ensure_ascii=False)+'\n')
 report=dict(checked_at=datetime.datetime.now(datetime.timezone.utc).isoformat(),topic_groups=len(topicset),daily_sessions=len(curriculum),resources=len(resources),videos=sum(r['kind']=='video' for r in resources),exact_daily_reference_groups=exact,topic_links=sum(len(b['resources']) for b in bindings if not b.get('subtopic')),daily_links=sum(len(b['resources']) for b in bindings if b.get('subtopic')),excluded=[dict(key=k,url=r['url'],reason=checks.get(k,{}).get('reason','not checked')) for k,r in RESOURCES.items() if k not in valid])
 (ROOT/'resource-collector/data/coverage.json').write_text(json.dumps(report,indent=2)+'\n')
 print(json.dumps({k:v for k,v in report.items() if k!='excluded'},indent=2))
if __name__=='__main__':main()
