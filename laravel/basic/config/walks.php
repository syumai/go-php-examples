<?php

// Each stop gives the walking time from the start, before any breaks.
return [
    'yanaka' => [
        'name' => 'Yanaka',
        'subtitle' => 'Shopping streets and shrine gates',
        'stops' => [
            [0, 'Nippori Station', 'Leave by the west exit. Follow the narrow street towards the Yuyake Dandan steps.'],
            [12, 'Yanaka Ginza', 'Walk down the steps into the shopping street. Pause for a croquette before turning south along Yomise Street.'],
            [35, 'Nezu Shrine', 'Cross into the shrine grounds and follow the row of vermilion gates on the hillside.'],
        ],
    ],
    'kanda' => [
        'name' => 'Kanda',
        'subtitle' => 'Railway bridges and secondhand books',
        'stops' => [
            [0, 'Hijiri Bridge', 'Start above the Kanda River. Look east to see the trains cross the water, then head north towards the shrine.'],
            [15, 'Kanda Myojin', 'Take a lap of the courtyard. Return towards Ochanomizu and walk downhill past the musical instrument shops.'],
            [50, 'Jimbocho', 'Finish on Yasukuni Avenue. Browse the book stalls under the awnings or duck into a coffee shop.'],
        ],
    ],
    'sumida' => [
        'name' => 'Sumida',
        'subtitle' => 'Riverside paths and skyline views',
        'stops' => [
            [0, 'Kuramae', 'Start among the workshops and stationery shops. Head east to the river and turn north along the terrace.'],
            [40, 'Azuma Bridge', 'Take a break by the red bridge. Cross to the east bank for a view back towards Asakusa.'],
            [75, 'Sumida Park', 'Walk north under the cherry trees. Finish by the pond with Tokyo Skytree rising above the rooftops.'],
        ],
    ],
];
