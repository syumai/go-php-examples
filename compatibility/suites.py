import json
from pathlib import Path

root = Path(__file__).resolve().parent
laravel = root.parent / "laravel" / "basic"
suites = {
    "laravel/framework": "Hashing/Hasher Config/Repository Container/Container Container/ContainerCall Routing/RouteUri Routing/RouteAction Routing/RouteCollection Support/SupportArr Support/SupportCollection Support/SupportHtmlString Encryption/Encrypter Database/DatabaseSQLiteBuilder Database/DatabaseSQLiteProcessor Database/DatabaseSQLiteQueryGrammar Database/DatabaseSQLiteSchemaGrammar Database/DatabaseQueryBuilder Database/DatabaseConnection",
    "symfony/routing": "Route RouteCollection RouteCompiler RequestContext Matcher/UrlMatcher Generator/UrlGenerator CompiledRoute Router",
    "symfony/http-foundation": "ParameterBag HeaderBag RequestStack JsonResponse Cookie Request Response AcceptHeaderItem AcceptHeader FileBag InputBag RedirectResponse ResponseHeaderBag ServerBag StreamedJsonResponse StreamedResponse TargetedCacheControl UriSigner UrlHelper",
    "symfony/http-kernel": "Controller/ArgumentResolver Controller/ControllerResolver Event/ControllerEvent Event/ExceptionEvent Exception/HttpException",
    "symfony/console": "Input/ArgvInput Input/InputArgument Input/InputOption Input/InputDefinition Formatter/OutputFormatter",
    "slim/slim": "App CallableResolver Routing/Route Routing/RouteParser Routing/RouteCollector",
    "slim/psr7": "Body Cookies Environment Header Headers Message NonBufferedBody Request Response UploadedFile Uri",
    "symfony/validator": "ConstraintViolation ConstraintViolationList Constraints/ChoiceValidator Constraints/NotBlankValidator Constraints/RangeValidator Constraints/RegexValidator Constraints/EmailValidator Constraints/BicValidator Constraints/CardSchemeValidator Constraints/DateValidator Constraints/DateTimeValidator Constraints/IbanValidator Constraints/IpValidator Constraints/IsbnValidator Constraints/LengthValidator Constraints/LuhnValidator Constraints/TimeValidator Constraints/UrlValidator Constraints/UuidValidator Constraints/HostnameValidator Constraints/GreaterThanValidator Constraints/WordCount Constraints/WordCountValidator Constraints/NoSuspiciousCharactersValidator Constraints/TimezoneValidator",
    "doctrine/collections": "ArrayCollection Criteria ExpressionBuilder ClosureExpressionVisitor DerivedCollection AbstractLazyArrayCollection AbstractLazyCollection Collection",
    "guzzlehttp/psr7": "Message Query Request Response Uri UriNormalizer UriResolver AppendStream BufferStream CachingStream DroppingStream FnStream Header InflateStream LazyOpenStream LimitStream MimeType MultipartStream NoSeekStream PumpStream ServerRequest StreamDecoratorTrait UploadedFile UriComparator Utils",
    "php-di/php-di": "UnitTest/Container UnitTest/ContainerBuilder UnitTest/ContainerGet UnitTest/Attributes/Inject UnitTest/Attributes/Injectable",
    "monolog/monolog": "Monolog/Level Monolog/Handler/TestHandler Monolog/Registry Monolog/Utils Monolog/Formatter/JsonFormatter Monolog/Processor/PsrLogMessageProcessor",
    "twig/twig": "Lexer Parser Compiler Environment Markup AbstractTwigCallable BlockChain CallMacro ContainerRuntimeLoader CustomExtension DeprecatedCallableInfo Error ExpressionParser FactoryRuntimeLoader FileExtensionEscapingStrategy NodeTraverser Source TemplateEscapeStrategy TemplateWrapper TokenStream TwigMacro",
}


def arguments(name):
    base = laravel if name == "laravel/framework" else root
    package = next(
        p
        for p in json.loads((base / "composer.lock").read_text())["packages"]
        if p["name"] == name
    )
    folder = (
        Path("compatibility/upstream") / name / package["source"]["reference"] / "tests"
    )
    files = [str(folder / (f + "Test.php")) for f in suites[name].split()]
    runner = runners.get(name, "tools")
    args = [
        f"compatibility/{runner}/vendor/bin/phpunit",
        "--do-not-cache-result",
        "--colors=never",
        "--bootstrap",
        "compatibility/bootstrap.php",
    ]
    if runner == "phpunit9":
        # PHPUnit 9 accepts a single positional path.
        config = folder / "selected.xml"
        entries = "".join(f"<file>{f}Test.php</file>" for f in suites[name].split())
        (root.parent / config).write_text(
            f'<phpunit><testsuites><testsuite name="PSR7">{entries}</testsuite></testsuites></phpunit>'
        )
        return [*args, "--configuration", str(config)]
    if runner == "tools":
        args.extend(["--extension", r"Symfony\Bridge\PhpUnit\SymfonyExtension"])
    return [*args, "--no-configuration", "--no-progress", "--display-skipped", *files]


runners = {
    "guzzlehttp/psr7": "phpunit9",
    "php-di/php-di": "phpunit11",
    "monolog/monolog": "phpunit11",
}
