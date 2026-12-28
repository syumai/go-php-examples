<?php

use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\HttpKernel\Controller\ArgumentResolver;
use Symfony\Component\HttpKernel\Controller\ControllerResolver;
use Symfony\Component\HttpKernel\HttpKernel;
use Symfony\Component\Routing\Route;
use Symfony\Component\Routing\RouteCollection;
use Symfony\Component\Routing\RequestContext;
use Symfony\Component\Routing\Matcher\UrlMatcher;
use Symfony\Component\Yaml\Yaml;
use GraphQL\Type\Definition\ObjectType;
use GraphQL\Type\Definition\Type;

return [
    'symfony/http-kernel' => ['Dispatch an HTTP request to a controller', function () {
        $kernel = new HttpKernel(new Symfony\Component\EventDispatcher\EventDispatcher(),
            new ControllerResolver(), null, new ArgumentResolver());
        $request = Request::create('/hello?n=42');
        $request->attributes->set('_controller', fn (Request $r) => new Response((string) $r->query->getInt('n')));
        return $kernel->handle($request)->getContent() === '42';
    }],
    'symfony/routing' => ['Match a path parameter', function () {
        $routes = new RouteCollection();
        $routes->add('post', new Route('/posts/{slug}'));
        return (new UrlMatcher($routes, new RequestContext()))->match('/posts/hello')['slug'] === 'hello';
    }],
    'symfony/console' => ['Bind command arguments', function () {
        $input = new Symfony\Component\Console\Input\StringInput('Ada');
        $input->bind(new Symfony\Component\Console\Input\InputDefinition([
            new Symfony\Component\Console\Input\InputArgument('name'),
        ]));
        return $input->getArgument('name') === 'Ada';
    }],
    'symfony/cache' => ['Save and get a cache item', function () {
        $cache = new Symfony\Component\Cache\Adapter\ArrayAdapter();
        $cache->save($cache->getItem('answer')->set(42));
        return $cache->getItem('answer')->get() === 42;
    }],
    'symfony/validator' => ['Reject a negative number', fn () =>
        count(Symfony\Component\Validator\Validation::createValidator()->validate(
            -1, new Symfony\Component\Validator\Constraints\Positive())) === 1],
    'symfony/serializer' => ['Encode JSON', fn () =>
        (new Symfony\Component\Serializer\Serializer([], [new Symfony\Component\Serializer\Encoder\JsonEncoder()]))
            ->serialize(['n'=>42], 'json') === '{"n":42}'],
    'symfony/yaml' => ['Round-trip nested YAML', fn () =>
        Yaml::parse(Yaml::dump(['x'=>[1,2]])) === ['x'=>[1,2]]],
    'symfony/dom-crawler' => ['Extract HTML text with XPath', fn () =>
        (new Symfony\Component\DomCrawler\Crawler('<p>Hello</p>'))->filterXPath('//p')->text() === 'Hello'],
    'symfony/css-selector' => ['Convert CSS to XPath', fn () =>
        str_contains((new Symfony\Component\CssSelector\CssSelectorConverter())->toXPath('article h2'), 'h2')],
    'slim/slim' => ['Route a PSR-7 request', function () {
        $app = Slim\Factory\AppFactory::create();
        $app->get('/hello/{name}', function ($request, $response, $args) {
            $response->getBody()->write('Hello '.$args['name']);
            return $response;
        });
        $request = (new Slim\Psr7\Factory\ServerRequestFactory())->createServerRequest('GET','/hello/Ada');
        return (string) $app->handle($request)->getBody() === 'Hello Ada';
    }],
    'twig/twig' => ['Render an escaped template', function () {
        $twig = new Twig\Environment(new Twig\Loader\ArrayLoader(['hello'=>'Hello {{ name }}']));
        return $twig->render('hello', ['name'=>'<Ada>']) === 'Hello &lt;Ada&gt;';
    }],
    'php-di/php-di' => ['Resolve a dependency', function () {
        $builder = new DI\ContainerBuilder();
        $builder->addDefinitions(['answer'=>fn () => 42]);
        return $builder->build()->get('answer') === 42;
    }],
    'doctrine/collections' => ['Filter a collection', fn () =>
        (new Doctrine\Common\Collections\ArrayCollection([1,2,3]))->filter(fn ($n) => $n % 2 === 0)->first() === 2],
    'doctrine/dbal' => ['Execute a SQLite query and roll back a transaction', function () {
        $db = Doctrine\DBAL\DriverManager::getConnection(['driver'=>'pdo_sqlite','memory'=>true]);
        $db->executeStatement('CREATE TABLE posts (id INTEGER PRIMARY KEY, title TEXT)');
        $db->insert('posts', ['title' => 'First']);
        $db->beginTransaction();
        $db->insert('posts', ['title' => 'Second']);
        $db->rollBack();
        $query = $db->createQueryBuilder()->select('title')->from('posts')
            ->where('id >= ?')->setParameter(0, 1);
        return $query->executeQuery()->fetchFirstColumn() === ['First'];
    }],
    'illuminate/collections' => ['Map and sum a collection', fn () =>
        collect([1,2,3])->map(fn ($n) => $n * 7)->sum() === 42],
    'guzzlehttp/guzzle' => ['Execute a request with a mock handler', function () {
        $mock = new GuzzleHttp\Handler\MockHandler([new GuzzleHttp\Psr7\Response(201, [], 'created')]);
        $client = new GuzzleHttp\Client(['handler'=>$mock]);
        return (string) $client->post('https://example.test/')->getBody() === 'created';
    }],
    'guzzlehttp/psr7' => ['Replace a URI query', fn () =>
        (string) (new GuzzleHttp\Psr7\Uri('https://example.test/p'))->withQuery('x=1') === 'https://example.test/p?x=1'],
    'monolog/monolog' => ['Write a structured log record', function () {
        $handler = new Monolog\Handler\TestHandler();
        (new Monolog\Logger('demo', [$handler]))->info('hello');
        return $handler->hasInfo('hello');
    }],
    'nesbot/carbon' => ['Compute a leap day', fn () =>
        Carbon\CarbonImmutable::parse('2024-02-28', 'UTC')->addDay()->toDateString() === '2024-02-29'],
    'dragonmantank/cron-expression' => ['Calculate the next cron run', fn () =>
        (new Cron\CronExpression('*/15 * * * *'))->getNextRunDate('2025-01-01 12:01')->format('H:i') === '12:15'],
    'composer/semver' => ['Check a package constraint', fn () => Composer\Semver\Semver::satisfies('1.2.3','^1.0')],
    'nikic/php-parser' => ['Parse a PHP expression into an AST', fn () =>
        (new PhpParser\ParserFactory())->createForNewestSupportedVersion()->parse('<?php echo 42;')[0] instanceof PhpParser\Node\Stmt\Echo_],
    'vlucas/phpdotenv' => ['Parse a dotenv string', fn () => Dotenv\Dotenv::parse('ANSWER=42')['ANSWER'] === '42'],
    'league/commonmark' => ['Render a Markdown heading', fn () =>
        trim((string) (new League\CommonMark\CommonMarkConverter())->convert('# Hello')) === '<h1>Hello</h1>'],
    'erusev/parsedown' => ['Render Markdown emphasis', fn () =>
        (new Parsedown())->text('**Hello**') === '<p><strong>Hello</strong></p>'],
    'league/csv' => ['Read a quoted CSV field', fn () =>
        League\Csv\Reader::fromString('1,"A,B"')->first() === ['1','A,B']],
    'league/flysystem' => ['In-memory read/write with extension-based MIME detection', function () {
        $fs = new League\Flysystem\Filesystem(new League\Flysystem\InMemory\InMemoryFilesystemAdapter(
            mimeTypeDetector: new League\MimeTypeDetection\ExtensionMimeTypeDetector()
        ));
        $fs->write('notes/example.txt','Hello');
        return $fs->read('notes/example.txt') === 'Hello';
    }],
    'league/uri' => ['Read the host of a URI', fn () =>
        League\Uri\Uri::new('https://example.org/foo')->getHost() === 'example.org'],
    'ramsey/uuid' => ['Generate and parse a UUID', function () {
        $id = Ramsey\Uuid\Uuid::uuid4();
        return Ramsey\Uuid\Uuid::fromString($id->toString())->equals($id);
    }],
    'brick/math' => ['Multiply large integers', fn () =>
        (string) Brick\Math\BigInteger::of('123456789123456789')->multipliedBy(10) === '1234567891234567890'],
    'webmozart/assert' => ['Check a non-empty string', function () {
        Webmozart\Assert\Assert::stringNotEmpty('ok');
        return true;
    }],
    'fakerphp/faker' => ['Generate a formatted value', fn () =>
        strlen(Faker\Factory::create('en_US')->numerify('####')) === 4],
    'egulias/email-validator' => ['Validate an email address', fn () =>
        (new Egulias\EmailValidator\EmailValidator())->isValid('ada@example.org',new Egulias\EmailValidator\Validation\RFCValidation())],
    'phpmailer/phpmailer' => ['Compose a MIME message without delivery', function () {
        $mail = new PHPMailer\PHPMailer\PHPMailer(true);
        $mail->setFrom('from@example.org');
        $mail->addAddress('to@example.org');
        $mail->Subject = 'Hello';
        $mail->Body = 'Test body';
        return $mail->preSend() && str_contains($mail->getSentMIMEMessage(), 'Test body');
    }],
    'firebase/php-jwt' => ['Sign and verify HS256 and RS256 tokens', function () {
        $key = random_bytes(32);
        $jwt = Firebase\JWT\JWT::encode(['sub'=>'demo'], $key, 'HS256');
        $claims = Firebase\JWT\JWT::decode($jwt, new Firebase\JWT\Key($key, 'HS256'));
        $private = openssl_pkey_new(['private_key_bits' => 2048]);
        $public = openssl_pkey_get_details($private)['key'];
        $signed = Firebase\JWT\JWT::encode(['sub'=>'demo'], $private, 'RS256');
        return $claims->sub === 'demo'
            && Firebase\JWT\JWT::decode($signed, new Firebase\JWT\Key($public, 'RS256'))->sub === 'demo';
    }],
    'predis/predis' => ['Build a Redis command without a connection', fn () =>
        (new Predis\Client())->createCommand('get', ['key'])->getId() === 'GET'],
    'webonyx/graphql-php' => ['Execute a GraphQL query', function () {
        $type = new ObjectType(['name'=>'Query', 'fields'=>[
            'answer'=>['type'=>Type::int(), 'resolve'=>fn () => 42],
        ]]);
        $schema = new GraphQL\Type\Schema(['query'=>$type]);
        return GraphQL\GraphQL::executeQuery($schema, '{answer}')->toArray() === ['data'=>['answer'=>42]];
    }],
    'phpoffice/phpspreadsheet' => ['Set and read a spreadsheet cell', function () {
        $sheet = (new PhpOffice\PhpSpreadsheet\Spreadsheet())->getActiveSheet();
        $sheet->setCellValue('A1', 'Tokyo');
        return $sheet->getCell('A1')->getValue() === 'Tokyo';
    }],
    'intervention/image' => ['Create a GD image', fn () =>
        Intervention\Image\ImageManager::gd()->create(2, 2)->width() === 2],
    'dompdf/dompdf' => ['Render a PDF in memory', function () {
        $pdf = new Dompdf\Dompdf();
        $pdf->loadHtml('<p>Hello</p>');
        $pdf->render();
        return str_starts_with($pdf->output(), '%PDF');
    }],
    'cakephp/validation' => ['Reject an empty required name', function () {
        $validator = (new Cake\Validation\Validator())->notEmptyString('name');
        return isset($validator->validate(['name'=>''])['name']);
    }],
    'laminas/laminas-diactoros' => ['Read a JSON response', function () {
        $response = new Laminas\Diactoros\Response\JsonResponse(['value'=>42]);
        return (string) $response->getBody() === '{"value":42}';
    }],
    'nette/utils' => ['Convert case in a UTF-8 string', fn () =>
        Nette\Utils\Strings::upper('café') === 'CAFÉ'],
    'mustache/mustache' => ['Render a Mustache variable', fn () =>
        (new Mustache\Engine())->render('Hello {{name}}', ['name'=>'Ada']) === 'Hello Ada'],
    'symfony/mailer' => ['Prepare mail with a null transport', function () {
        $mail = (new Symfony\Component\Mime\Email())->from('ada@example.org')->to('ben@example.org')
            ->subject('Hello')->text('Test');
        $transport = new Symfony\Component\Mailer\Transport\NullTransport();
        return $transport->send($mail)->getOriginalMessage()->getSubject() === 'Hello';
    }],
    'opis/closure' => ['Round-trip a locally created closure', function () {
        $encoded = Opis\Closure\serialize(fn ($n) => $n + 1);
        return Opis\Closure\unserialize($encoded)(41) === 42;
    }],
    'phpoffice/phpword' => ['Create a document and add text', function () {
        $doc = new PhpOffice\PhpWord\PhpWord();
        $section = $doc->addSection();
        return $section->addText('Hello')->getText() === 'Hello';
    }],
    'symfony/expression-language' => ['Evaluate an expression', fn () =>
        (new Symfony\Component\ExpressionLanguage\ExpressionLanguage())->evaluate('x * 7', ['x'=>6]) === 42],
    'symfony/finder' => ['Find a local PHP source file', fn () =>
        (new Symfony\Component\Finder\Finder())->files()->depth(0)->in(__DIR__.'/tools/fixtures')->name('example.php')->count() === 1],
    'symfony/filesystem' => ['Create, read and delete a temporary file', function () {
        $fs = new Symfony\Component\Filesystem\Filesystem();
        $path = $fs->tempnam(sys_get_temp_dir(), 'check');
        try {
            $fs->dumpFile($path, 'ok');
            return $fs->readFile($path) === 'ok';
        } finally {
            $fs->remove($path);
        }
    }],
    'symfony/string' => ['Turn a string into camel case', fn () =>
        (string) Symfony\Component\String\u('Hello World')->camel() === 'helloWorld'],
    'symfony/translation' => ['Translate with an array loader', function () {
        $tr = new Symfony\Component\Translation\Translator('ja');
        $tr->addLoader('array', new Symfony\Component\Translation\Loader\ArrayLoader());
        $tr->addResource('array', ['hello'=>'こんにちは'], 'ja');
        return $tr->trans('hello') === 'こんにちは';
    }],
    'symfony/uid' => ['Round-trip a UUID', function () {
        $id = Symfony\Component\Uid\Uuid::v4();
        return $id->equals(Symfony\Component\Uid\Uuid::fromString((string) $id));
    }],
    'doctrine/inflector' => ['Pluralize a noun', fn () =>
        Doctrine\Inflector\InflectorFactory::create()->build()->pluralize('child') === 'children'],
    'league/mime-type-detection' => ['Detect a MIME type from an extension', fn () =>
        (new League\MimeTypeDetection\ExtensionMimeTypeDetector())->detectMimeTypeFromPath('book.pdf') === 'application/pdf'],
    'symfony/http-foundation' => ['Parse a JSON request and negotiate languages', function () {
        $request = Request::create('/api', 'POST', [], [], [], [
            'CONTENT_TYPE' => 'application/json', 'HTTP_ACCEPT_LANGUAGE' => 'fr;q=0.5, ja',
        ], '{"id":42}');
        return $request->toArray() === ['id' => 42] && $request->getPreferredLanguage(['fr', 'ja']) === 'ja';
    }],
    'symfony/event-dispatcher' => ['Respect priority and stop propagation', function () {
        $events = new Symfony\Component\EventDispatcher\EventDispatcher();
        $events->addListener('save', fn () => throw new RuntimeException('Propagation continued'));
        $events->addListener('save', fn ($e) => $e->stopPropagation(), 10);
        return $events->dispatch(new Symfony\Contracts\EventDispatcher\Event(), 'save')->isPropagationStopped();
    }],
    'symfony/mime' => ['Encode a Unicode email subject', function () {
        $message = (new Symfony\Component\Mime\Email())->from('a@example.com')->to('b@example.com')
            ->subject('東京')->text('message');
        return str_contains(strtolower($message->toString()), 'subject: =?utf-8?');
    }],
    'symfony/clock' => ['Advance a mock clock across midnight', function () {
        $clock = new Symfony\Component\Clock\MockClock('2024-02-28 23:59:59 UTC');
        $clock->sleep(2);
        return $clock->now()->format('Y-m-d H:i:s') === '2024-02-29 00:00:01';
    }],
    'symfony/var-exporter' => ['Restore shared object identity', function () {
        $item = (object) ['id' => 42];
        $copy = eval('return '.Symfony\Component\VarExporter\VarExporter::export([$item, $item]).';');
        return $copy[0] === $copy[1] && $copy[0] !== $item && $copy[1]->id === 42;
    }],
    'symfony/var-dumper' => ['Inspect an array without printing it', fn () =>
        str_contains((new Symfony\Component\VarDumper\Dumper\CliDumper())->dump(
            (new Symfony\Component\VarDumper\Cloner\VarCloner())->cloneVar(['answer' => 42]), true
        ), 'answer')],
    'guzzlehttp/promises' => ['Recover from a rejected promise', fn () =>
        (new GuzzleHttp\Promise\RejectedPromise('bad'))->otherwise(fn ($reason) => strlen($reason))
            ->then(fn ($n) => $n * 14)->wait() === 42],
    'slim/psr7' => ['Keep the original request immutable', function () {
        $request = (new Slim\Psr7\Factory\ServerRequestFactory())->createServerRequest('GET', '/a');
        $copy = $request->withHeader('X-Tag', ['a', 'b']);
        return !$request->hasHeader('X-Tag') && $copy->getHeaderLine('x-tag') === 'a,b';
    }],
    'nikic/fast-route' => ['Dispatch constrained route parameters', function () {
        $router = FastRoute\simpleDispatcher(fn ($r) => $r->addRoute('GET', '/items/{id:\d+}', 'item'));
        return $router->dispatch('GET', '/items/42') === [FastRoute\Dispatcher::FOUND, 'item', ['id' => '42']]
            && $router->dispatch('GET', '/items/x')[0] === FastRoute\Dispatcher::NOT_FOUND;
    }],
    'league/container' => ['Resolve a shared factory once', function () {
        $container = new League\Container\Container();
        $container->addShared('test', fn () => new stdClass());
        return $container->get('test') === $container->get('test');
    }],
    'league/config' => ['Validate typed configuration', function () {
        $config = new League\Config\Configuration(['limit' => Nette\Schema\Expect::int()->min(1)]);
        $config->set('limit', 42);
        return $config->get('limit') === 42;
    }],
    'league/flysystem-memory' => ['Move a binary file and check its size', function () {
        $fs = new League\Flysystem\Filesystem(new League\Flysystem\InMemory\InMemoryFilesystemAdapter(
            mimeTypeDetector: new League\MimeTypeDetection\ExtensionMimeTypeDetector()
        ));
        $fs->write('a', "a\0b");
        $fs->move('a', 'dir/b');
        return !$fs->fileExists('a') && $fs->fileSize('dir/b') === 3 && $fs->read('dir/b') === "a\0b";
    }],
    'nette/schema' => ['Reject a value below a numeric minimum', function () {
        try {
            (new Nette\Schema\Processor())->process(Nette\Schema\Expect::int()->min(1), 0);
            return false;
        } catch (Nette\Schema\ValidationException $e) {
            return true;
        }
    }],
    'masterminds/html5' => ['Parse malformed HTML into a DOM tree', function () {
        $doc = (new Masterminds\HTML5())->loadHTML('<main><p>one<p>two</main>');
        return $doc->getElementsByTagName('p')->item(1)->textContent === 'two';
    }],
    'ramsey/collection' => ['Filter a typed collection', fn () =>
        (new Ramsey\Collection\Collection('int', [1, 2, 3]))->filter(fn ($n) => $n > 1)->count() === 2],
    'phpoption/phpoption' => ['Map present and absent values', fn () =>
        PhpOption\Option::fromValue(21)->map(fn ($n) => 2 * $n)->get() === 42
        && PhpOption\Option::fromValue(null)->getOrElse('fallback') === 'fallback'],
    'composer/pcre' => ['Extract Unicode named captures', function () {
        return Composer\Pcre\Preg::isMatch('/^(?<city>\p{L}+)$/u', '東京', $matches) && $matches['city'] === '東京';
    }],
    'illuminate/macroable' => ['Bind a closure to a macro receiver', function () {
        $instance = new class {
            use Illuminate\Support\Traits\Macroable;
            private int $base = 21;
        };
        $instance::macro('twice', function () { return $this->base * 2; });
        return $instance->twice() === 42;
    }],
    'laravel/serializable-closure' => ['Serialize a closure with a captured variable', function () {
        $factor = 7;
        $object = new Laravel\SerializableClosure\SerializableClosure(fn ($value) => $value * $factor);
        return unserialize(serialize($object))(6) === 42;
    }],
    'dflydev/dot-access-data' => ['Update nested configuration by path', function () {
        $data = new Dflydev\DotAccessData\Data();
        $data->set('user.email', 'a@example.com');
        return $data->get('user')['email'] === 'a@example.com';
    }],
];
