<?php

// Runs every case in ../cases through ruudvdd/ogm and writes ../fixtures/<group>.json with a
// provenance header.

declare(strict_types=1);

require __DIR__ . '/vendor/autoload.php';

use Ruudvdd\OGM\Generator;
use Ruudvdd\OGM\Validator;

$casesDir = dirname(__DIR__) . '/cases';
$outDir = dirname(__DIR__) . '/fixtures';
@mkdir($outDir, 0o755, true);

$installed = json_decode((string) file_get_contents(__DIR__ . '/vendor/composer/installed.json'), true);
$versions = [];
foreach ($installed['packages'] ?? $installed as $package) {
    $versions[$package['name']] = $package['version'];
}
ksort($versions);

foreach (glob($casesDir . '/*.json') ?: [] as $file) {
    $group = basename($file, '.json');
    $cases = json_decode((string) file_get_contents($file), true, flags: JSON_THROW_ON_ERROR);
    $out = [];
    foreach ($cases['cases'] as $case) {
        $out[] = ['id' => $case['id'], 'out' => dispatch($case)];
    }
    $fixture = [
        'generated_by' => [
            'generator' => 'conformance/php/generate.php',
            'php' => PHP_VERSION,
            'packages' => $versions,
        ],
        'group' => $group,
        'cases' => $out,
    ];
    file_put_contents("$outDir/$group.json", json_encode($fixture, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE) . "\n");
}

/** @param array<string, mixed> $case */
function dispatch(array $case): mixed
{
    $validator = new Validator();
    $generator = new Generator();

    return match ($case['fn']) {
        'isValid' => ['valid' => $validator->isValid($case['input'])],
        'digitsAreValid' => ['valid' => $validator->digitsAreValid($case['input'])],
        'generate' => runGenerate($generator, $case),
        default => throw new InvalidArgumentException("unknown fn {$case['fn']}"),
    };
}

/** @param array<string, mixed> $case */
function runGenerate(Generator $generator, array $case): array
{
    if (isset($case['seed'])) {
        mt_srand((int) $case['seed']);
    }

    $warnings = [];
    set_error_handler(static function (int $severity, string $message) use (&$warnings): bool {
        $warnings[] = $message;
        return true;
    });

    try {
        $value = $generator->generate((bool) $case['formatted'], $case['prefix']);
        $result = ['value' => $value];
        if ($warnings !== []) {
            $result['warnings'] = $warnings;
        }
        return $result;
    } catch (Throwable $e) {
        return ['error' => get_class($e), 'message' => $e->getMessage()];
    } finally {
        restore_error_handler();
    }
}
