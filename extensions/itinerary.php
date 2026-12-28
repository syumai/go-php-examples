<?php
$stops = new Ds\Set(array_slice($argv, 1) ?: ['Kanda', 'Ueno', 'Kanda', 'Asakusa']);
$route = $stops->toArray();
$payload = igbinary_serialize($route);

if (extension_loaded('lzf')) {
    $restored = lzf_decompress(lzf_compress($payload));
} else {
    $restored = brotli_uncompress(brotli_compress($payload));
}

if (igbinary_unserialize($restored) !== $route) {
    throw new RuntimeException('Itinerary failed to round-trip');
}
if (extension_loaded('uuid')) {
    $id = uuid_create(UUID_TYPE_RANDOM);
    if (!uuid_is_valid($id)) {
        throw new RuntimeException('Invalid itinerary ID');
    }
    echo "Trip $id\n";
}
echo implode(' -> ', $route), PHP_EOL;
