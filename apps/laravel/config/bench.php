<?php

// Settings of the framework benchmark that the default skeleton does not have.
return [
    // eloquent (the headline row) or pdo (the labelled raw SQL row).
    'notes_data_path' => env('NOTES_DATA_PATH', 'eloquent'),
];
