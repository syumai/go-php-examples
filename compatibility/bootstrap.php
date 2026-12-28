<?php

$namespaces = [
    'laravel/framework' => 'Illuminate\\Tests',
    'doctrine/collections' => 'Doctrine\\Tests\\Common\\Collections',
    'symfony/validator' => 'Symfony\\Component\\Validator\\Tests',
    'guzzlehttp/psr7' => 'GuzzleHttp\\Tests\\Psr7',
    'php-di/php-di' => 'DI\\Test',
    'monolog/monolog' => 'Monolog',
    'slim/slim' => 'Slim\\Tests',
    'slim/psr7' => 'Slim\\Tests\\Psr7',
    'twig/twig' => 'Twig\\Tests',
    'symfony/console' => 'Symfony\\Component\\Console\\Tests',
    'symfony/routing' => 'Symfony\\Component\\Routing\\Tests',
    'symfony/http-kernel' => 'Symfony\\Component\\HttpKernel\\Tests',
    'symfony/http-foundation' => 'Symfony\\Component\\HttpFoundation\\Tests',
];
foreach (array_slice($GLOBALS["argv"], 1) as $arg) {
    if (!preg_match('#^(compatibility/upstream/([^/]+/[^/]+)/[a-f0-9]{40}/tests)/#', $arg, $match)) {
        continue;
    }
    [, $directory, $package] = $match;
    $loader = require ($package === 'laravel/framework' ? __DIR__.'/../laravel/basic' : __DIR__).'/vendor/autoload.php';
    $prefix = $namespaces[$package].'\\';
    $loader->addPsr4($prefix, dirname(__DIR__).'/'.$directory.($package === 'monolog/monolog' ? '/Monolog' : ''));
    if (str_starts_with($package, 'slim/') || $package === 'monolog/monolog') {
        require dirname(__DIR__).'/'.$directory.'/bootstrap.php';
    }
    break;
}
