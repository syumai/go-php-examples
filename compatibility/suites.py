import json
from pathlib import Path

root = Path(__file__).resolve().parent
suites = {
    "laravel/framework": "Config/Repository Container/Container Container/ContainerCall Routing/RouteUri Routing/RouteAction Routing/RouteCollection Support/SupportArr Support/SupportCollection Support/SupportHtmlString",
    "symfony/routing": "Route RouteCollection RouteCompiler RequestContext Matcher/UrlMatcher Generator/UrlGenerator",
    "symfony/http-foundation": "ParameterBag HeaderBag RequestStack JsonResponse Cookie Request Response",
    "symfony/http-kernel": "Controller/ArgumentResolver Controller/ControllerResolver Event/ControllerEvent Event/ExceptionEvent Exception/HttpException",
    "symfony/console": "Input/ArgvInput Input/InputArgument Input/InputOption Input/InputDefinition Formatter/OutputFormatter",
    "slim/slim": "App CallableResolver Routing/Route Routing/RouteParser Routing/RouteCollector",
    "slim/psr7": "Body Cookies Headers Request Response Uri",
    "symfony/validator": "ConstraintViolation ConstraintViolationList Constraints/ChoiceValidator Constraints/NotBlankValidator Constraints/RangeValidator Constraints/RegexValidator Constraints/EmailValidator",
    "doctrine/collections": "ArrayCollection Criteria ExpressionBuilder ClosureExpressionVisitor DerivedCollection",
    "guzzlehttp/psr7": "Message Query Request Response Uri UriNormalizer UriResolver",
    "php-di/php-di": "UnitTest/Container UnitTest/ContainerBuilder UnitTest/ContainerGet UnitTest/Attributes/Inject UnitTest/Attributes/Injectable",
    "monolog/monolog": "Monolog/Level Monolog/Handler/TestHandler Monolog/Registry Monolog/Utils Monolog/Formatter/JsonFormatter Monolog/Processor/PsrLogMessageProcessor",
    "twig/twig": "Lexer Parser Compiler Environment Markup",
}


def arguments(name):
    base = root.parent / "laravel" if name == "laravel/framework" else root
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
