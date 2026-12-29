"""Editorial candidates. Nothing is published until verify.py confirms the destination.
Bindings use subject + topic slugs, rather than ambiguous topic titles.
Only public URLs and short editorial labels are maintained here.
"""
RESOURCES = {}
def add(key, provider, kind, url, label, **extra):
    RESOURCES[key] = dict(key=key, provider=provider, kind=kind, url=url, label=label, **extra)

def series(provider,kind,base,rows):
    for line in rows.strip().splitlines():
        key,path,label=line.split('|',2)
        add(key,provider,kind,base+path,label)

series('GeeksforGeeks','article','https://www.geeksforgeeks.org/dsa/', '''
gfg-arrays|array-data-structure-guide/|Arrays: operations and common patterns
gfg-complexity|analysis-algorithms-big-o-analysis/|Big-O analysis
gfg-strings|string-data-structure/|String data structures and algorithms
gfg-search|binary-search/|Binary search
gfg-sort|sorting-algorithms/|Sorting algorithms
gfg-recursion|introduction-to-recursion-2/|Recursion
gfg-two-pointers|two-pointers-technique/|Two pointers
gfg-hash|hashing-data-structure/|Hashing
gfg-window|window-sliding-technique/|Sliding window
gfg-prefix|prefix-sum-array-implementation-applications-competitive-programming/|Prefix sums
gfg-list|linked-list-data-structure/|Linked lists
gfg-stack|stack-data-structure/|Stacks
gfg-queue|queue-data-structure/|Queues
gfg-tree|binary-tree-data-structure/|Binary trees
gfg-bst|binary-search-tree-data-structure/|Binary search trees
gfg-heap|heap-data-structure/|Heaps and priority queues
gfg-backtrack|backtracking-algorithms/|Backtracking
gfg-greedy|greedy-algorithms/|Greedy algorithms
gfg-graph|graph-data-structure-and-algorithms/|Graph algorithms
gfg-bfs|breadth-first-search-or-bfs-for-a-graph/|Breadth-first search
gfg-dfs|depth-first-search-or-dfs-for-a-graph/|Depth-first search
gfg-dp|dynamic-programming/|Dynamic programming
gfg-trie|trie-insert-and-search/|Tries
gfg-bits|bitwise-operators-in-c-cpp/|Bitwise operators
gfg-sweep|sweep-line-algorithm-introduction-and-closest-pair/|Sweep line algorithms
''')
series('W3Schools','tutorial','https://www.w3schools.com/', '''
w3-dsa|dsa/index.php|Data structures and algorithms tutorial
w3-java|java/default.asp|Java tutorial
w3-java-vars|java/java_variables.asp|Java variables
w3-java-operators|java/java_operators.asp|Java operators
w3-java-input|java/java_user_input.asp|Java user input
w3-java-if|java/java_conditions.asp|Java conditions
w3-java-loops|java/java_while_loop.asp|Java loops
w3-java-methods|java/java_methods.asp|Java methods
w3-java-arrays|java/java_arrays.asp|Java arrays
w3-java-strings|java/java_strings.asp|Java strings
w3-java-oop|java/java_oop.asp|Java object-oriented programming
w3-java-classes|java/java_classes.asp|Java classes and objects
w3-java-inherit|java/java_inheritance.asp|Java inheritance
w3-java-interface|java/java_interface.asp|Java interfaces
w3-java-exceptions|java/java_try_catch.asp|Java exceptions
w3-java-list|java/java_arraylist.asp|Java ArrayList
w3-java-map|java/java_hashmap.asp|Java HashMap
w3-java-threads|java/java_threads.asp|Java threads
w3-java-lambda|java/java_lambda.asp|Java lambdas
w3-git|git/default.asp|Git tutorial
w3-sql|sql/default.asp|SQL tutorial
w3-sql-joins|sql/sql_join.asp|SQL joins
w3-sql-group|sql/sql_groupby.asp|SQL grouping
w3-html|html/default.asp|HTML tutorial
w3-forms|html/html_forms.asp|HTML forms
w3-css|css/default.asp|CSS tutorial
w3-flex|css/css3_flexbox.asp|CSS Flexbox
w3-grid|css/css_grid.asp|CSS Grid
w3-js|js/default.asp|JavaScript tutorial
w3-js-promises|js/js_promise.asp|JavaScript promises
w3-js-async|js/js_async.asp|JavaScript async/await
w3-ts|typescript/index.php|TypeScript tutorial
w3-react|react/default.asp|React tutorial
''')
series('TutorialsPoint','tutorial','https://www.tutorialspoint.com/', '''
tp-dsa|data_structures_algorithms/index.htm|Data structures and algorithms tutorial
tp-arrays|data_structures_algorithms/array_data_structure.htm|Array data structure
tp-linked|data_structures_algorithms/linked_list_algorithms.htm|Linked lists
tp-stack|data_structures_algorithms/stack_algorithm.htm|Stack algorithms
tp-queue|data_structures_algorithms/dsa_queue.htm|Queue algorithms
tp-tree|data_structures_algorithms/tree_data_structure.htm|Tree data structures
tp-graph|data_structures_algorithms/graph_data_structure.htm|Graph data structures
tp-sort|data_structures_algorithms/sorting_algorithms.htm|Sorting algorithms
tp-dp|data_structures_algorithms/dynamic_programming.htm|Dynamic programming
tp-java|java/index.htm|Java tutorial
tp-oop|java/java_object_classes.htm|Java objects and classes
tp-exceptions|java/java_exceptions.htm|Java exception handling
tp-collections|java/java_collections.htm|Java collections
tp-sql|sql/index.htm|SQL tutorial
tp-network|data_communication_computer_network/index.htm|Computer networking tutorial
tp-spring|spring_boot/index.htm|Spring Boot tutorial
tp-jpa|jpa/index.htm|JPA tutorial
tp-html|html/index.htm|HTML tutorial
tp-css|css/index.htm|CSS tutorial
tp-js|javascript/index.htm|JavaScript tutorial
tp-ts|typescript/index.htm|TypeScript tutorial
tp-react|reactjs/index.htm|React tutorial
tp-docker|docker/index.htm|Docker tutorial
tp-design|design_pattern/index.htm|Design patterns tutorial
''')
series('CP-Algorithms','reference','https://cp-algorithms.com/', '''
cp-binary|num_methods/binary_search.html|Binary search and binary search on an answer
cp-dsu|data_structures/disjoint_set_union.html|Disjoint set union
cp-bfs|graph/breadth-first-search.html|Breadth-first search
cp-dfs|graph/depth-first-search.html|Depth-first search
cp-dijkstra|graph/dijkstra.html|Dijkstra's shortest paths
cp-mst|graph/mst_kruskal.html|Kruskal's minimum spanning tree
cp-topo|graph/topological-sort.html|Topological sorting
cp-dp|dynamic_programming/intro-to-dp.html|Introduction to dynamic programming
cp-knapsack|dynamic_programming/knapsack.html|Knapsack dynamic programming
cp-lis|sequences/longest_increasing_subsequence.html|Longest increasing subsequence
cp-segment|data_structures/segment_tree.html|Segment trees
cp-fenwick|data_structures/fenwick.html|Fenwick trees
cp-lca|graph/lca_binary_lifting.html|Lowest common ancestor
cp-z|string/z-function.html|Z-function for string matching
cp-prefix|string/prefix-function.html|Prefix function and KMP
cp-sieve|algebra/sieve-of-eratosthenes.html|Sieve of Eratosthenes
cp-bit|algebra/bit-manipulation.html|Bit manipulation
cp-sweep|geometry/intersecting_segments.html|Sweep line and segment intersection
''')
series('VisuAlgo','practice','https://visualgo.net/en/', '''
visual-sort|sorting|Sorting visualizations
visual-list|list|Linked lists, stacks, and queues
visual-tree|bst|Binary search tree visualizations
visual-heap|heap|Heap visualizations
visual-graph|dfsbfs|Graph traversal visualizations
visual-trie|trie|Trie visualizations
''')
series('Oracle Java','official','https://docs.oracle.com/javase/tutorial/', '''
java-basics|java/nutsandbolts/index.html|Java language basics (JDK 8 tutorial)
java-methods|java/javaOO/methods.html|Defining methods
java-arrays|java/nutsandbolts/arrays.html|Arrays
java-strings|java/data/strings.html|Strings
java-classes|java/javaOO/classes.html|Classes and objects
java-inheritance|java/IandI/subclasses.html|Inheritance
java-interfaces|java/IandI/createinterface.html|Interfaces
java-exceptions|essential/exceptions/index.html|Exceptions and resource handling
java-collections|collections/index.html|Collections framework
java-generics|java/generics/index.html|Generics
java-streams|collections/streams/index.html|Stream operations
java-concurrency|essential/concurrency/index.html|Concurrency
java-files|essential/io/fileio.html|File I/O
java-jdbc|jdbc/basics/index.html|JDBC database access
''')
series('dev.java','official','https://dev.java/learn/', '''
dev-java|language-basics/|Modern Java language basics
dev-records|records/|Java records
dev-lambdas|lambdas/|Lambda expressions
dev-collections|api/collections-framework/|Collections framework overview
dev-streams|api/streams/|The Stream API
''')
series('Git','official','https://git-scm.com/book/en/v2/', '''
git-start|Getting-Started-About-Version-Control|About version control
git-branch|Git-Branching-Branches-in-a-Nutshell|Git branches
''')
series('PostgreSQL','official','https://www.postgresql.org/docs/current/', '''
pg-tutorial|tutorial.html|PostgreSQL tutorial
pg-ddl|ddl.html|Data definition and constraints
pg-query|queries.html|Queries and joins
pg-window|tutorial-window.html|Window functions
pg-index|indexes.html|Indexes
pg-explain|using-explain.html|Using EXPLAIN
pg-transaction|transaction-iso.html|Transaction isolation
pg-cte|queries-with.html|WITH queries and CTEs
''')
series('MDN Web Docs','official','https://developer.mozilla.org/en-US/docs/', '''
mdn-http|Web/HTTP/Overview|Overview of HTTP
mdn-methods|Web/HTTP/Reference/Methods|HTTP request methods
mdn-cookies|Web/HTTP/Guides/Cookies|HTTP cookies
mdn-html|Learn_web_development/Core/Structuring_content|Structuring content with HTML
mdn-forms|Learn_web_development/Extensions/Forms|Web forms
mdn-css|Learn_web_development/Core/Styling_basics|CSS styling basics
mdn-flex|Web/CSS/CSS_flexible_box_layout/Basic_concepts_of_flexbox|Basic concepts of Flexbox
mdn-grid|Web/CSS/CSS_grid_layout/Basic_concepts_of_grid_layout|Basic concepts of grid layout
mdn-responsive|Learn_web_development/Core/CSS_layout/Responsive_Design|Responsive design
mdn-js|Web/JavaScript/Guide|JavaScript guide
mdn-closures|Web/JavaScript/Guide/Closures|Closures
mdn-arrays|Web/JavaScript/Reference/Global_Objects/Array|JavaScript arrays
mdn-modules|Web/JavaScript/Guide/Modules|JavaScript modules
mdn-promises|Web/JavaScript/Guide/Using_promises|Using promises
mdn-async|Web/JavaScript/Reference/Statements/async_function|Async functions
mdn-dom|Web/API/Document_Object_Model/Introduction|Introduction to the DOM
mdn-events|Learn_web_development/Core/Scripting/Events|Events
mdn-fetch|Web/API/Fetch_API/Using_Fetch|Using Fetch
mdn-loop|Web/JavaScript/Reference/Execution_model|JavaScript execution model
''')
series('Spring','official','https://', '''
spring-rest|spring.io/guides/gs/rest-service/|Building a RESTful web service
spring-di|docs.spring.io/spring-framework/reference/core/beans.html|IoC container and dependency injection
spring-boot|docs.spring.io/spring-boot/reference/|Spring Boot reference
spring-jpa|spring.io/guides/gs/accessing-data-jpa/|Accessing data with JPA
spring-data|docs.spring.io/spring-data/jpa/reference/|Spring Data JPA reference
spring-security|docs.spring.io/spring-security/reference/|Spring Security reference
spring-test|spring.io/guides/gs/testing-web/|Testing the web layer
spring-cache|spring.io/guides/gs/caching/|Caching data
spring-async|spring.io/guides/gs/async-method/|Asynchronous methods
spring-actuator|spring.io/guides/gs/actuator-service/|Actuator service
''')
series('Official documentation','official','https://', '''
ts-handbook|www.typescriptlang.org/docs/handbook/intro.html|TypeScript handbook
ts-narrow|www.typescriptlang.org/docs/handbook/2/narrowing.html|TypeScript narrowing
ts-generics|www.typescriptlang.org/docs/handbook/2/generics.html|TypeScript generics
ts-utility|www.typescriptlang.org/docs/handbook/utility-types.html|TypeScript utility types
react-learn|react.dev/learn|React quick start and concepts
react-state|react.dev/learn/managing-state|Managing React state
react-effect|react.dev/learn/synchronizing-with-effects|Synchronizing with effects
react-hooks|react.dev/reference/react/hooks|React hooks reference
react-router|reactrouter.com/start/declarative/installation|React Router declarative mode
react-testing|testing-library.com/docs/react-testing-library/intro/|React Testing Library
next-learn|nextjs.org/learn|Next.js official course
next-app|nextjs.org/docs/app|Next.js App Router documentation
next-data|nextjs.org/docs/app/getting-started/fetching-data|Next.js data fetching
next-server|nextjs.org/docs/app/getting-started/server-and-client-components|Server and Client Components
next-actions|nextjs.org/docs/app/getting-started/mutating-data|Server Actions and updating data
docker-start|docs.docker.com/get-started/|Get started with Docker
docker-build|docs.docker.com/build/concepts/dockerfile/|Dockerfile concepts
docker-compose|docs.docker.com/compose/|Docker Compose
actions-start|docs.github.com/en/actions/get-started/understand-github-actions|Understanding GitHub Actions
actions-secrets|docs.github.com/en/actions/security-for-github-actions/security-guides/using-secrets-in-github-actions|Using secrets in GitHub Actions
aws-cloud|docs.aws.amazon.com/whitepapers/latest/aws-overview/introduction.html|Overview of Amazon Web Services
aws-iam|docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html|IAM security best practices
aws-ec2|docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts.html|Amazon EC2 concepts
aws-s3|docs.aws.amazon.com/AmazonS3/latest/userguide/Welcome.html|Amazon S3 user guide
aws-vpc|docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html|Amazon VPC
nginx|docs.nginx.com/nginx/admin-guide/web-server/reverse-proxy/|Nginx reverse proxy
redis|redis.io/docs/latest/develop/|Develop with Redis
kafka|kafka.apache.org/intro|Apache Kafka introduction
rabbitmq|www.rabbitmq.com/tutorials|RabbitMQ tutorials
kubernetes|kubernetes.io/docs/tutorials/kubernetes-basics/|Learn Kubernetes basics
kube-probes|kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/|Kubernetes health probes
kube-deploy|kubernetes.io/docs/concepts/workloads/controllers/deployment/|Kubernetes deployments and rollouts
terraform|developer.hashicorp.com/terraform/tutorials|Terraform tutorials
opentelemetry|opentelemetry.io/docs/concepts/observability-primer/|Observability primer
sre|sre.google/sre-book/table-of-contents/|Google Site Reliability Engineering book
sre-incident|sre.google/sre-book/managing-incidents/|Managing incidents
junit|docs.junit.org/current/user-guide/|JUnit user guide
maven|maven.apache.org/guides/getting-started/|Maven getting started
openapi|spec.openapis.org/oas/latest.html|OpenAPI specification
owasp|owasp.org/www-project-top-ten/|OWASP Top 10
owasp-cheats|cheatsheetseries.owasp.org/|OWASP defensive cheat sheets
system-primer|github.com/donnemartin/system-design-primer|System Design Primer
patterns|microservices.io/patterns/|Microservices patterns
aws-retries|aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/|Timeouts, retries, and backoff with jitter
aws-idempotent|aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/|Making retries safe with idempotent APIs
design-patterns|refactoring.guru/design-patterns|Design patterns catalogue
linux|ubuntu.com/tutorials/command-line-for-beginners|Linux command line for beginners
gh-readme|docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes|Writing project READMEs
gh-project|docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects|Planning projects on GitHub
amazon-interview|www.amazon.jobs/content/en/how-we-hire/interview-prep/behavioral-interview-prep|Behavioral interview preparation
''')
# AI documentation is linked for reading; following these guides does not imply
# that hosted inference or every linked platform feature is free.
series('AI reference documentation','official','https://', '''
hf-llm|huggingface.co/learn/llm-course/chapter1/1|Hugging Face LLM course
hf-token|huggingface.co/learn/llm-course/chapter2/4|Tokenizers
hf-generation|huggingface.co/docs/transformers/main/en/generation_strategies|Text generation strategies
anthropic-prompt|docs.anthropic.com/en/docs/build-with-claude/prompt-engineering/overview|Prompt engineering overview
openai-structured|platform.openai.com/docs/guides/structured-outputs|Structured outputs
openai-tools|platform.openai.com/docs/guides/function-calling|Function calling
openai-embedding|platform.openai.com/docs/guides/embeddings|Embeddings guide
openai-retrieval|platform.openai.com/docs/guides/retrieval|Retrieval guide
openai-evals|platform.openai.com/docs/guides/evals|Evaluation guide
openai-prod|platform.openai.com/docs/guides/production-best-practices|Production best practices
openai-safety|platform.openai.com/docs/guides/safety-best-practices|Safety best practices
anthropic-agents|www.anthropic.com/engineering/building-effective-agents|Building effective agents
anthropic-context|www.anthropic.com/engineering/effective-context-engineering-for-ai-agents|Effective context engineering for agents
anthropic-tools|www.anthropic.com/engineering/writing-tools-for-agents|Writing tools for agents
anthropic-multi|www.anthropic.com/engineering/multi-agent-research-system|Multi-agent research system
mcp-intro|modelcontextprotocol.io/docs/getting-started/intro|Introduction to Model Context Protocol
mcp-architecture|modelcontextprotocol.io/docs/learn/architecture|MCP architecture
mcp-server|modelcontextprotocol.io/docs/develop/build-server|Build an MCP server
mcp-security|modelcontextprotocol.io/specification/latest/basic/security_best_practices|MCP security best practices
agents-quick|openai.github.io/openai-agents-python/quickstart/|Agents SDK quickstart
agents-tools|openai.github.io/openai-agents-python/tools/|Agents SDK tools
agents-handoff|openai.github.io/openai-agents-python/handoffs/|Agent handoffs
agents-sessions|openai.github.io/openai-agents-python/sessions/|Agent sessions
agents-tracing|openai.github.io/openai-agents-python/tracing/|Agent tracing
agents-guard|openai.github.io/openai-agents-python/guardrails/|Agent guardrails
langgraph|docs.langchain.com/oss/python/langgraph/overview|LangGraph overview
lang-memory|docs.langchain.com/oss/python/langgraph/memory|Agent memory and persistence
lang-hitl|docs.langchain.com/oss/python/langgraph/interrupts|Human-in-the-loop interrupts
lang-rag|docs.langchain.com/oss/python/langchain/rag|Build a RAG agent
lang-retrieval|docs.langchain.com/oss/python/langchain/retrieval|Retrieval and RAG architectures
qdrant|qdrant.tech/documentation/concepts/search/|Vector similarity search
faiss|github.com/facebookresearch/faiss/wiki|FAISS vector search documentation
rag-eval|docs.ragas.io/en/stable/concepts/metrics/|RAG evaluation metrics
owasp-llm|genai.owasp.org/llm-top-10/|OWASP risks for LLM applications
''')
# Video metadata is fetched from YouTube oEmbed. Titles/author names are never
# guessed, and unavailable/private/deleted videos are excluded by the verifier.
for key,video,label in [
 ('video-dsa','8hly31xKli0','Algorithms and data structures course'),
 ('video-dsa-deep','RBSGKlAvoiM','Data structures course'),
 ('video-java','grEKMHGYyns','Java course'),
 ('video-spring','9SGDpanrc8U','Spring Boot course'),
 ('video-js','PkZNo7MFNFg','JavaScript course'),
 ('video-ts','30LWjhZzg50','TypeScript course'),
 ('video-react','bMknfKXIFA8','React course'),
 ('video-html','pQN-pnXPaVg','HTML course'),
 ('video-css','1Rs2ND1ryYc','CSS course'),
 ('video-sql','HXV3zeQKqGY','SQL course'),
 ('video-git','RGOj5yH7evk','Git and GitHub course'),
 ('video-docker','3c-iBn73dDE','Docker course'),
 ('video-kube','X48VuDVv0do','Kubernetes course'),
 ('video-linux','sWbUDq4S6Y8','Linux command line course'),
 ('video-llm','zjkBMFhNj_g','Introduction to large language models'),
 ('video-llm-build','kCc8FmEb1nY','Building a language model'),
 ('video-aws','3hLmDS179YE','AWS cloud course'),
 ('video-terraform','SLB_c_ayRMo','Terraform course'),
 ('video-system','F2FmTdLtb_4','System design course'),
 ('video-dp','oBt53YbR9Kk','Dynamic programming course'),
 ('video-graph','tWVWeAqZ0WU','Graph algorithms course'),
 ('video-next','wm5gMKuwSYk','Next.js course'),
 ('video-api','WXsD0ZgxjRw','API course'),
]: add(key,'YouTube','video','https://www.youtube.com/watch?v='+video,label)

TOPICS = {}
def bind(subject,slug,keys): TOPICS[subject+':'+slug]=keys.split()

def dsa(slug,keys):bind('DSA',slug,keys)
dsa('algorithm-foundations','gfg-complexity w3-dsa tp-dsa video-dsa')
dsa('complexity-arrays-strings','gfg-arrays gfg-strings gfg-complexity tp-arrays video-dsa')
dsa('searching-sorting-prefix','gfg-search gfg-sort gfg-prefix cp-binary visual-sort video-dsa')
dsa('recursion-sorting-pointers','gfg-recursion gfg-two-pointers gfg-sort tp-sort video-dsa')
dsa('hashing-sliding-window','gfg-hash gfg-window gfg-two-pointers video-dsa')
dsa('arrays-hashing-mixed','gfg-arrays gfg-hash gfg-prefix video-dsa')
dsa('linked-lists','gfg-list tp-linked visual-list video-dsa-deep')
dsa('stacks-and-queues','gfg-stack gfg-queue tp-stack tp-queue visual-list video-dsa-deep')
dsa('binary-search-intervals','cp-binary gfg-search gfg-sort video-dsa')
dsa('binary-trees','gfg-tree tp-tree visual-tree video-dsa-deep')
dsa('binary-search-trees','gfg-bst visual-tree tp-tree video-dsa-deep')
dsa('heaps-priority-queues','gfg-heap visual-heap video-dsa-deep')
dsa('backtracking','gfg-backtrack gfg-recursion video-dsa')
dsa('greedy','gfg-greedy gfg-sort video-dsa')
dsa('graphs-traversal','gfg-graph cp-bfs cp-dfs visual-graph video-graph')
dsa('graphs-advanced','cp-topo cp-dsu cp-dijkstra gfg-graph video-graph')
dsa('dp-1d','cp-dp gfg-dp tp-dp video-dp')
dsa('dp-knapsack-grid','cp-knapsack gfg-dp video-dp')
dsa('dp-strings-subsequences','cp-lis gfg-dp video-dp')
dsa('tries-bits-math','gfg-trie cp-bit cp-sieve visual-trie video-dsa-deep')
dsa('advanced-array-string','gfg-arrays gfg-strings gfg-two-pointers video-dsa')
dsa('advanced-window-hashing','gfg-window gfg-hash gfg-prefix video-dsa')
dsa('window-mastery','gfg-window gfg-strings gfg-two-pointers video-dsa')
dsa('search-on-answer','cp-binary gfg-search video-dsa')
dsa('advanced-trees','cp-lca cp-segment gfg-tree video-dsa-deep')
dsa('heaps-streams-design','gfg-heap visual-heap video-dsa-deep')
dsa('constraint-backtracking','gfg-backtrack gfg-recursion video-dsa')
dsa('graphs-connectivity','cp-dsu cp-bfs cp-dfs video-graph')
dsa('graphs-weighted','cp-dijkstra cp-mst gfg-graph video-graph')
dsa('dp-intervals-stocks','cp-dp gfg-dp video-dp')
dsa('dp-strings-hard','cp-lis gfg-dp video-dp')
dsa('dp-advanced','cp-dp cp-knapsack cp-lis video-dp')
dsa('design-ds','gfg-hash gfg-heap gfg-trie java-collections video-dsa-deep')
dsa('trie-bit-patterns','gfg-trie cp-bit visual-trie video-dsa-deep')
dsa('greedy-scheduling','gfg-greedy gfg-sort video-dsa')
dsa('interval-sweep','cp-sweep gfg-sort gfg-two-pointers video-dsa')
for slug in ['revision-linear','revision-linear-final']:
 dsa(slug,'gfg-arrays gfg-list gfg-stack cp-binary video-dsa')
for slug in ['revision-trees','revision-trees-graphs-dp']:
 dsa(slug,'gfg-tree gfg-heap gfg-graph gfg-dp video-dsa-deep')
for slug in ['revision-graphs-dp']:
 dsa(slug,'gfg-graph cp-dsu gfg-dp video-graph video-dp')
for slug in ['weak-area-repair','mock-block-1','mock-block-2','timed-mock-1','weak-area-drill-1','timed-mock-2','timed-mock-3','pattern-integration','timed-mock-4','full-mock-loops','final-pattern-review','program-finale']:
 dsa(slug,'w3-dsa tp-dsa gfg-arrays gfg-graph video-dsa')

for slug,keys in {
 'java-basics':'dev-java java-basics w3-java tp-java video-java',
 'methods-arrays-strings':'java-methods java-arrays java-strings w3-java-methods video-java',
 'oop-foundations':'java-classes w3-java-oop tp-oop video-java',
 'oop-depth-and-exceptions':'java-inheritance java-interfaces java-exceptions dev-records w3-java-exceptions video-java',
 'collections-and-generics':'dev-collections java-generics w3-java-list w3-java-map tp-collections video-java',
 'modern-java-and-tooling':'dev-lambdas dev-streams java-concurrency maven junit video-java',
 'git-and-linux':'git-start git-branch linux w3-git video-git video-linux',
}.items():bind('FOUNDATIONS',slug,keys)
for slug,keys in {
 'sql-basics':'pg-tutorial pg-ddl pg-query w3-sql tp-sql video-sql',
 'database-depth':'pg-window pg-index pg-explain pg-transaction pg-cte java-jdbc video-sql',
 'networking-and-http':'mdn-http mdn-methods mdn-cookies tp-network video-api',
}.items():bind('DATA_NETWORKS',slug,keys)
for slug,keys in {
 'spring-and-rest':'spring-rest spring-di spring-boot tp-spring video-spring',
 'spring-data-jpa':'spring-jpa spring-data tp-jpa video-spring',
 'spring-security':'spring-security owasp owasp-cheats video-spring',
 'backend-quality':'spring-test spring-cache spring-async spring-actuator junit openapi video-spring',
}.items():bind('BACKEND',slug,keys)
for slug,keys in {
 'html-and-css':'mdn-html mdn-css mdn-forms mdn-flex mdn-grid w3-html w3-css tp-html video-html video-css',
 'javascript-core':'mdn-js mdn-closures mdn-arrays mdn-modules w3-js tp-js video-js',
 'javascript-async-and-browser':'mdn-dom mdn-events mdn-promises mdn-async mdn-loop mdn-fetch w3-js-promises video-js',
 'typescript':'ts-handbook ts-narrow ts-generics ts-utility w3-ts tp-ts video-ts',
 'react-basics':'react-learn react-state react-effect w3-react tp-react video-react',
 'react-depth':'react-hooks react-state react-router react-testing video-react',
 'next-js':'next-learn next-app next-server next-data next-actions video-next',
}.items():bind('FRONTEND',slug,keys)
for slug,keys in {
 'docker':'docker-start docker-build docker-compose tp-docker video-docker',
 'ci-cd':'actions-start actions-secrets docker-build video-git',
 'cloud-and-nginx':'aws-cloud aws-iam aws-ec2 aws-s3 aws-vpc nginx video-aws',
}.items():bind('DEVOPS',slug,keys)
for slug,keys in {
 'system-design':'system-primer aws-retries aws-idempotent patterns video-system',
 'design-principles-and-final-revision':'design-patterns tp-design patterns system-primer video-system',
 'distributed-systems-in-practice':'patterns aws-idempotent aws-retries sre opentelemetry video-system',
 'design-walkthroughs':'system-primer patterns aws-idempotent video-system',
}.items():bind('ARCHITECTURE',slug,keys)
bind('ADV_BACKEND','concurrency-performance','java-concurrency dev-streams java-collections video-java')
bind('ADV_BACKEND','reliable-messaging-caching','redis kafka rabbitmq aws-retries aws-idempotent')
for slug,keys in {
 'llm-foundations':'hf-llm hf-token hf-generation video-llm video-llm-build',
 'prompting-structured-output':'anthropic-prompt openai-structured openai-tools hf-llm video-llm',
 'embeddings-retrieval':'openai-embedding lang-retrieval openai-retrieval qdrant faiss rag-eval',
}.items():bind('AI_FOUNDATIONS',slug,keys)
for slug,keys in {
 'agents-101':'anthropic-agents agents-quick agents-tools openai-tools',
 'tool-use-model-context-protocol':'mcp-intro mcp-architecture mcp-server mcp-security anthropic-tools',
 'planning-orchestration':'anthropic-agents langgraph lang-hitl agents-quick',
 'memory-context-engineering':'anthropic-context lang-memory agents-sessions',
 'multi-agent-patterns':'anthropic-multi agents-handoff langgraph anthropic-agents',
}.items():bind('AGENTIC_AI',slug,keys)
for slug,keys in {
 'evaluating-agents':'openai-evals agents-tracing rag-eval',
 'securing-agentic-systems':'owasp-llm mcp-security agents-guard openai-safety',
 'operating-llm-apps':'openai-prod agents-tracing opentelemetry sre-incident',
}.items():bind('AI_PRODUCTION',slug,keys)
for slug,keys in {
 'project-1-rag-study-assistant':'lang-rag lang-retrieval openai-retrieval rag-eval',
 'project-2-tool-using-personal-agent':'agents-quick agents-tools agents-sessions agents-guard openai-evals',
 'project-3-multi-agent-workflow':'agents-handoff anthropic-multi langgraph agents-tracing openai-evals',
}.items():bind('AI_PROJECTS',slug,keys)
bind('CLOUD_PLATFORM','containers-at-scale','kubernetes kube-probes kube-deploy video-kube')
bind('CLOUD_PLATFORM','infrastructure-as-code-delivery','terraform actions-start opentelemetry sre-incident video-terraform')
bind('CAREER','behavioral-project-storytelling','amazon-interview gh-readme gh-project')
bind('CAREER','ai-engineer-interviews','hf-llm anthropic-agents openai-evals owasp-llm system-primer video-llm')
bind('CAPSTONE','capstone-sprint-i','gh-project agents-quick spring-rest react-learn gh-readme')
bind('CAPSTONE','capstone-sprint-ii','openai-evals agents-guard docker-compose opentelemetry gh-readme')
bind('CAPSTONE','spaced-revision-i','dev-java pg-tutorial spring-boot react-learn docker-start video-java')
bind('CAPSTONE','spaced-revision-ii','anthropic-agents hf-llm lang-retrieval owasp-llm system-primer video-llm')
bind('CAPSTONE','program-finale','gh-project gh-readme amazon-interview')

# Exact daily references override the broadest topic selection in the UI.
# These rules deliberately list concepts; they do not send private curriculum
# text to external search or generation services.
SUBTOPIC_RULES = [
 ('FOUNDATIONS',r'^Variables, primitive','w3-java-vars'),
 ('FOUNDATIONS',r'^Operators, expressions','w3-java-operators'),
 ('FOUNDATIONS',r'^Input with Scanner','w3-java-input'),
 ('FOUNDATIONS',r'^if, else-if','w3-java-if'),
 ('FOUNDATIONS',r'^for, while','w3-java-loops'),
 ('FOUNDATIONS',r'^Methods:','java-methods'),
 ('FOUNDATIONS',r'^1D arrays|^2D arrays','java-arrays w3-java-arrays'),
 ('FOUNDATIONS',r'^String,','java-strings w3-java-strings'),
 ('FOUNDATIONS',r'^Classes, objects','java-classes w3-java-classes'),
 ('FOUNDATIONS',r'^Inheritance,','java-inheritance w3-java-inherit'),
 ('FOUNDATIONS',r'^Abstract classes','java-interfaces w3-java-interface'),
 ('FOUNDATIONS',r'^Exceptions:','java-exceptions tp-exceptions'),
 ('FOUNDATIONS',r'^List:','w3-java-list java-collections'),
 ('FOUNDATIONS',r'^Map:','w3-java-map java-collections'),
 ('FOUNDATIONS',r'^Generics,','java-generics'),
 ('FOUNDATIONS',r'^Lambdas,','dev-lambdas w3-java-lambda'),
 ('FOUNDATIONS',r'^Streams:','dev-streams'),
 ('FOUNDATIONS',r'^File I/O','java-files'),
 ('FOUNDATIONS',r'^Threads,|^Executors,','java-concurrency w3-java-threads'),
 ('FOUNDATIONS',r'^Maven lifecycle','maven junit'),
 ('FOUNDATIONS',r'^Branches,','git-branch'),
 ('DATA_NETWORKS',r'^Window functions','pg-window'),
 ('DATA_NETWORKS',r'^Indexes,','pg-index pg-explain'),
 ('DATA_NETWORKS',r'^Transactions,','pg-transaction'),
 ('DATA_NETWORKS',r'^Subqueries,','pg-cte'),
 ('DATA_NETWORKS',r'^Joins:','w3-sql-joins pg-query'),
 ('DATA_NETWORKS',r'^Aggregates,','w3-sql-group'),
 ('DATA_NETWORKS',r'^JDBC,','java-jdbc'),
 ('DATA_NETWORKS',r'^HTTP methods','mdn-methods'),
 ('DATA_NETWORKS',r'^HTTPS, TLS','mdn-cookies'),
 ('BACKEND',r'^Caching concepts','spring-cache redis'),
 ('BACKEND',r'^Async tasks','spring-async'),
 ('BACKEND',r'^Logging, Actuator','spring-actuator'),
 ('BACKEND',r'^OpenAPI','openapi'),
 ('BACKEND',r'^Integration and slice','spring-test'),
 ('FRONTEND',r'^Forms, tables','mdn-forms w3-forms'),
 ('FRONTEND',r'^Flexbox','mdn-flex w3-flex'),
 ('FRONTEND',r'^CSS Grid','mdn-grid w3-grid'),
 ('FRONTEND',r'^Responsive design','mdn-responsive'),
 ('FRONTEND',r'^Closures','mdn-closures'),
 ('FRONTEND',r'^Arrays and array','mdn-arrays'),
 ('FRONTEND',r'^Destructuring','mdn-modules'),
 ('FRONTEND',r'^DOM selection','mdn-dom'),
 ('FRONTEND',r'^Events,','mdn-events'),
 ('FRONTEND',r'^Callbacks and Promises','mdn-promises w3-js-promises'),
 ('FRONTEND',r'^async/await','mdn-async w3-js-async'),
 ('FRONTEND',r'^Event loop','mdn-loop'),
 ('FRONTEND',r'^Fetch API','mdn-fetch'),
 ('FRONTEND',r'^Unions, intersections','ts-narrow'),
 ('FRONTEND',r'^Generics$','ts-generics'),
 ('FRONTEND',r'^Utility types','ts-utility'),
 ('FRONTEND',r'^useEffect','react-effect'),
 ('FRONTEND',r'^useRef,','react-hooks'),
 ('FRONTEND',r'^Context and useReducer','react-state'),
 ('FRONTEND',r'^React Router','react-router'),
 ('FRONTEND',r'^Testing components','react-testing'),
 ('FRONTEND',r'^Server and Client','next-server'),
 ('FRONTEND',r'^Data fetching','next-data'),
 ('FRONTEND',r'^Server Actions','next-actions'),
 ('DEVOPS',r'^Writing Dockerfiles','docker-build'),
 ('DEVOPS',r'^Networks, ports','docker-compose'),
 ('DEVOPS',r'^Secrets, variables','actions-secrets'),
 ('DEVOPS',r'^IAM and least','aws-iam'),
 ('DEVOPS',r'^EC2 and','aws-ec2'),
 ('DEVOPS',r'^S3 and','aws-s3'),
 ('DEVOPS',r'^VPC,','aws-vpc'),
 ('DEVOPS',r'^Nginx reverse','nginx'),
 ('CLOUD_PLATFORM',r'^Health probes','kube-probes'),
 ('CLOUD_PLATFORM',r'^Rolling updates','kube-deploy'),
 ('CLOUD_PLATFORM',r'^Incident response','sre-incident'),
 ('CLOUD_PLATFORM',r'^Metrics, logs','opentelemetry'),
 ('AI_FOUNDATIONS',r'^Token','hf-token'),
 ('AI_FOUNDATIONS',r'^Embeddings:','openai-embedding'),
 ('AI_FOUNDATIONS',r'^Vector indexes','qdrant faiss'),
 ('AGENTIC_AI',r'^MCP tools|^Model Context Protocol:','mcp-architecture'),
 ('AGENTIC_AI',r'^Building an MCP server','mcp-server'),
 ('AGENTIC_AI',r'^Tool security','mcp-security'),
 ('AGENTIC_AI',r'^Human-in-the-loop','lang-hitl'),
 ('AGENTIC_AI',r'^Handoffs,','agents-handoff'),
 ('AGENTIC_AI',r'^State stores','lang-memory'),
 ('AI_PRODUCTION',r'^Tracing prompts','agents-tracing'),
 ('AI_PRODUCTION',r'^Incident playbooks','sre-incident'),
]

for key,replacement in {
 'dev-java':'java-basics', 'dev-records':'java-classes', 'dev-lambdas':'java-streams',
 'dev-collections':'java-collections', 'dev-streams':'java-streams',
}.items():
 for group,keys in TOPICS.items(): TOPICS[group]=list(dict.fromkeys(replacement if k==key else k for k in keys))
 SUBTOPIC_RULES[:]=[(a,b,' '.join(replacement if k==key else k for k in c.split())) for a,b,c in SUBTOPIC_RULES]

# Java 8 lessons are useful foundations; the resource list explicitly marks
# historical/versioned courses and recommends current docs for API behavior.
for key in ['video-java','video-react','video-aws','video-spring','video-next']:
 RESOURCES[key]['note']='Older/versioned course: use current documentation alongside it; framework or cloud-console details may differ.'
for key in ['java-basics','java-methods','java-arrays','java-strings','java-classes','java-inheritance','java-interfaces','java-exceptions','java-collections','java-generics','java-streams','java-concurrency','java-files','java-jdbc']:
 RESOURCES[key]['note']='Oracle JDK 8 tutorial: language foundations; consult current Java documentation for newer features.'
for key in ['gfg-bits','cp-bit','cp-sieve','cp-prefix','cp-z','cp-lca','cp-segment','cp-fenwick']:
 RESOURCES[key]['note']='Examples may use C or C++; apply the algorithmic ideas in your study language.'
for key in ['system-primer','design-patterns']:
 RESOURCES[key]['kind']='reference'
# Additional destinations discovered from provider navigation/public search,
# then checked individually. Search pages themselves are never resources.
add('java-current','dev.java','official','https://dev.java/learn/language/constructs/','Modern Java language basics')
add('java-fp-current','dev.java','official','https://dev.java/learn/language/fp/','Java generics, lambdas, and pattern matching')
add('java-collections-current','dev.java','official','https://dev.java/learn/api/collections-and-streams/','Java collections and streams')
add('hf-agents','Hugging Face','tutorial','https://huggingface.co/learn/agents-course/unit1/introduction','Introduction to agents')
add('hf-langgraph','Hugging Face','tutorial','https://huggingface.co/learn/agents-course/unit2/langgraph/introduction','Introduction to LangGraph')
add('agent-evals','OpenAI','official','https://developers.openai.com/api/docs/guides/agent-evals','Evaluate agent workflows')
for key,video,label in [
 ('video-agents','aS-Sp8q8F_Y','Introduction to agents'),
 ('video-mcp','DosHnyq78xY','Intro to MCP servers'),
 ('video-mcp-security','gYXLRMycVMk','MCP security fundamentals'),
 ('video-rag','I7_WXKhyGms','RAG and MCP fundamentals'),
 ('video-langgraph','jGg_1h0qzaM','LangGraph course'),
]:add(key,'YouTube','video','https://www.youtube.com/watch?v='+video,label)
for group in ['FOUNDATIONS:java-basics','FOUNDATIONS:methods-arrays-strings','FOUNDATIONS:oop-foundations']:
 TOPICS[group].insert(0,'java-current')
TOPICS['FOUNDATIONS:collections-and-generics'].insert(0,'java-collections-current')
TOPICS['FOUNDATIONS:modern-java-and-tooling'].insert(0,'java-fp-current')
TOPICS['AI_PRODUCTION:evaluating-agents']=['agent-evals','agents-tracing','rag-eval','video-langgraph']
for group in ['AGENTIC_AI:agents-101','AGENTIC_AI:planning-orchestration','AI_PROJECTS:project-2-tool-using-personal-agent']:
 TOPICS[group]+=['hf-agents','video-agents']
for group in ['AGENTIC_AI:planning-orchestration','AGENTIC_AI:memory-context-engineering','AGENTIC_AI:multi-agent-patterns','AI_PROJECTS:project-3-multi-agent-workflow']:
 TOPICS[group]+=['hf-langgraph','video-langgraph']
TOPICS['AGENTIC_AI:tool-use-model-context-protocol']+=['video-mcp']
TOPICS['AI_PRODUCTION:securing-agentic-systems']+=['video-mcp-security']
TOPICS['AI_FOUNDATIONS:embeddings-retrieval']+=['video-rag']
TOPICS['AI_PROJECTS:project-1-rag-study-assistant']+=['video-rag']
# Broader interview preparation does not need an unverified company careers URL.
TOPICS['CAREER:behavioral-project-storytelling']=['gh-readme','gh-project','system-primer']
TOPICS['CAPSTONE:program-finale']=['gh-project','gh-readme','sre']
# Daily DSA references are deliberately tied to a named technique. Generic
# mocks/review days keep topic guides rather than pretending to have an exact
# solution. A guide may explain the technique without solving that exercise.
SUBTOPIC_RULES += [
 ('DSA',r'^Time complexity|^Big-O','gfg-complexity'),
 ('DSA',r'^Array traversal|^Reverse and rotate|^Matrix traversal','gfg-arrays'),
 ('DSA',r'^String reversal|^Character frequency|^Group anagrams','gfg-strings'),
 ('DSA',r'^Binary search|^First and last occurrence|^Search in rotated|^Search on answer','cp-binary gfg-search'),
 ('DSA',r'^Bubble|^Insertion sort|^Merge sort|^Quicksort','gfg-sort visual-sort'),
 ('DSA',r'^Prefix sum|^Subarray sum using prefix','gfg-prefix'),
 ('DSA',r'^Recursion:|^Recursion on','gfg-recursion'),
 ('DSA',r'^Two pointers:|^Three-sum|^Two-sum','gfg-two-pointers'),
 ('DSA',r'^HashSet|^HashMap','gfg-hash'),
 ('DSA',r'^Sliding window|^Longest substring','gfg-window'),
 ('DSA',r'^Singly linked|^Reverse a linked|^Doubly linked|^Merge two sorted lists','gfg-list visual-list'),
 ('DSA',r'^Stack:|^Implement a stack|^Monotonic stack','gfg-stack'),
 ('DSA',r'^Queue:|^Implement a queue|^Circular queue','gfg-queue'),
 ('DSA',r'^Binary tree|^Tree traversal|^Inorder|^Preorder|^Postorder','gfg-tree'),
 ('DSA',r'^BST|^Binary search tree','gfg-bst visual-tree'),
 ('DSA',r'^Heap|^Priority queue|^Top-K|^Top K','gfg-heap visual-heap'),
 ('DSA',r'^Backtracking|^N-queens|^Sudoku','gfg-backtrack'),
 ('DSA',r'^Greedy','gfg-greedy'),
 ('DSA',r'^BFS|^Breadth-first','cp-bfs'),
 ('DSA',r'^DFS|^Depth-first','cp-dfs'),
 ('DSA',r'^Dijkstra','cp-dijkstra'),
 ('DSA',r'^Disjoint set|^Union.find','cp-dsu'),
 ('DSA',r'^Topological','cp-topo'),
 ('DSA',r'^Kruskal|^Minimum spanning','cp-mst'),
 ('DSA',r'^Knapsack|^0/1 knapsack|^Unbounded knapsack','cp-knapsack'),
 ('DSA',r'^Longest increasing','cp-lis'),
 ('DSA',r'^Trie','gfg-trie'),
 ('DSA',r'^Bit manipulation|^Bitwise|^XOR','cp-bit'),
 ('DSA',r'^Segment tree','cp-segment'),
 ('DSA',r'^Fenwick','cp-fenwick'),
 ('DSA',r'^Lowest common ancestor','cp-lca'),
 ('DSA',r'^KMP|^Prefix function','cp-prefix'),
 ('DSA',r'^Z-function','cp-z'),
 ('DSA',r'^Sweep line','cp-sweep'),
]
# Specific technical references for the daily AI concepts.
SUBTOPIC_RULES += [
 ('AI_FOUNDATIONS',r'^Tokenization|^Tokens','hf-token'),
 ('AI_FOUNDATIONS',r'^Sampling|^Temperature','hf-generation'),
 ('AI_FOUNDATIONS',r'^Structured output|^JSON schema','openai-structured'),
 ('AI_FOUNDATIONS',r'^Function calling|^Tool calling','openai-tools'),
 ('AI_FOUNDATIONS',r'^Retrieval evaluation','rag-eval'),
 ('AGENTIC_AI',r'^Tool calling and function','openai-tools agents-tools'),
 ('AGENTIC_AI',r'^Designing tool names|^Tool selection','anthropic-tools agents-tools'),
 ('AGENTIC_AI',r'^Agent failure modes','anthropic-agents'),
 ('AGENTIC_AI',r'^Short-term memory|^State stores','agents-sessions lang-memory'),
 ('AGENTIC_AI',r'^Compaction:|^Context budgeting','anthropic-context'),
 ('AGENTIC_AI',r'^Supervisor-worker|^Handoffs,','agents-handoff anthropic-multi'),
 ('AI_PRODUCTION',r'^Offline evals|^Outcome metrics|^Golden datasets|^LLM-as-judge|^Regression suites','agent-evals'),
 ('AI_PRODUCTION',r'^Direct and indirect prompt|^Tool abuse|^Data exfiltration','owasp-llm'),
 ('AI_PRODUCTION',r'^Least privilege|^Approval gates','agents-guard mcp-security'),
 ('AI_PRODUCTION',r'^Cost budgets|^Caching, batching|^Model routing','openai-prod'),
 ('AI_PROJECTS',r'^Ingestion pipeline|^Retrieval and reranking','lang-rag lang-retrieval'),
 ('AI_PROJECTS',r'^Handoff contracts','agents-handoff'),
 ('AI_PROJECTS',r'^Guardrails:','agents-guard'),
 ('AI_PROJECTS',r'^Tracing, evaluation','agents-tracing agent-evals'),
]
# Replace a migrated eval overview with its current agent evaluation guide.
for group,keys in TOPICS.items():TOPICS[group]=list(dict.fromkeys('agent-evals' if key=='openai-evals' else key for key in keys))
