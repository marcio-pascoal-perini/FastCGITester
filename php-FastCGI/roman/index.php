<?php
declare(strict_types=1);

/**
 * Converts a natural number (1 - 3999) to a Roman numeral.
 */
function intToRoman(int $num): string
{
    if ($num < 1 || $num > 3999) {
        throw new InvalidArgumentException('Natural number must be between 1 and 3999.');
    }

    $map = [
        'M'  => 1000,
        'CM' => 900,
        'D'  => 500,
        'CD' => 400,
        'C'  => 100,
        'XC' => 90,
        'L'  => 50,
        'XL' => 40,
        'X'  => 10,
        'IX' => 9,
        'V'  => 5,
        'IV' => 4,
        'I'  => 1,
    ];

    $result = '';
    foreach ($map as $roman => $value) {
        $matches = intdiv($num, $value);
        $result .= str_repeat($roman, $matches);
        $num %= $value;
    }

    return $result;
}

/**
 * Converts a strict valid Roman numeral (I - MMMCMXCIX) to a natural number.
 */
function romanToInt(string $roman): int
{
    $roman = strtoupper(trim($roman));

    if ($roman === '' || !preg_match('/^M{0,3}(CM|CD|D?C{0,3})(XC|XL|L?X{0,3})(IX|IV|V?I{0,3})$/', $roman)) {
        throw new InvalidArgumentException('Invalid Roman numeral format.');
    }

    $values = [
        'I' => 1,
        'V' => 5,
        'X' => 10,
        'L' => 50,
        'C' => 100,
        'D' => 500,
        'M' => 1000,
    ];

    $total = 0;
    $prev = 0;
    $len = strlen($roman);

    for ($i = $len - 1; $i >= 0; $i--) {
        $curr = $values[$roman[$i]];
        if ($curr < $prev) {
            $total -= $curr;
        } else {
            $total += $curr;
        }
        $prev = $curr;
    }

    return $total;
}

/**
 * Automatically detects whether the input is a natural number or Roman numeral
 * and returns the conversion details.
 *
 * @return array{input: string, type: string, output: string, error: ?string}
 */
function convertInput(string $rawInput): array
{
    $input = trim($rawInput);

    if ($input === '') {
        return [
            'input'  => '',
            'type'   => '',
            'output' => '',
            'error'  => 'Please enter a natural number or a Roman numeral.',
        ];
    }

    // Check if input is digits (natural number candidate)
    if (preg_match('/^[+-]?\d+$/', $input)) {
        $num = filter_var($input, FILTER_VALIDATE_INT);
        if ($num === false || $num < 1 || $num > 3999) {
            return [
                'input'  => $input,
                'type'   => 'Natural Number → Roman Numeral',
                'output' => '',
                'error'  => 'Please enter a natural number between 1 and 3999.',
            ];
        }

        return [
            'input'  => (string) $num,
            'type'   => 'Natural Number → Roman Numeral',
            'output' => intToRoman($num),
            'error'  => null,
        ];
    }

    // Treat as Roman numeral candidate
    try {
        $upper = strtoupper($input);
        $number = romanToInt($upper);
        return [
            'input'  => $upper,
            'type'   => 'Roman Numeral → Natural Number',
            'output' => (string) $number,
            'error'  => null,
        ];
    } catch (InvalidArgumentException $e) {
        return [
            'input'  => $input,
            'type'   => 'Roman Numeral → Natural Number',
            'output' => '',
            'error'  => 'Invalid input. Enter a valid natural number (1–3999) or valid Roman numeral (I–MMMCMXCIX).',
        ];
    }
}

/*
// CLI Mode Support (if invoked with argument or interactive stdin)
if (PHP_SAPI === 'cli' && isset($argv[1])) {
    $res = convertInput($argv[1]);
    if ($res['error'] !== null) {
        fwrite(STDERR, "Error: {$res['error']}" . PHP_EOL);
        exit(1);
    }
    echo "{$res['input']} ({$res['type']}) => {$res['output']}" . PHP_EOL;
    exit(0);
}
*/

$rawValue = $_POST['value'] ?? $_GET['value'] ?? null;
$result = $rawValue !== null ? convertInput((string) $rawValue) : null;

/*
// JSON response support if requested via Accept header or ?format=json
if (
    $result !== null &&
    (($_GET['format'] ?? '') === 'json' ||
     (isset($_SERVER['HTTP_ACCEPT']) && str_contains($_SERVER['HTTP_ACCEPT'], 'application/json')))
){
    header('Content-Type: application/json; charset=utf-8');
    echo json_encode($result, JSON_UNESCAPED_UNICODE | JSON_PRETTY_PRINT);
    exit;
}
*/

?>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Roman &harr; Natural Number Converter</title>
    <style>
        :root {
            --bg: #0f172a;
            --card: #1e293b;
            --border: #334155;
            --text: #f8fafc;
            --muted: #94a3b8;
            --accent: #38bdf8;
            --accent-hover: #0284c7;
            --success-bg: rgba(16, 185, 129, 0.12);
            --success-border: #10b981;
            --error-bg: rgba(239, 68, 68, 0.12);
            --error-border: #ef4444;
        }
        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }
        body {
            font-family: system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background-color: var(--bg);
            color: var(--text);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 1.5rem;
        }
        .container {
            width: 100%;
            max-width: 480px;
            background-color: var(--card);
            border: 1px solid var(--border);
            border-radius: 16px;
            padding: 2rem;
            box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.4);
        }
        h1 {
            font-size: 1.5rem;
            font-weight: 700;
            margin-bottom: 0.5rem;
            text-align: center;
        }
        p.subtitle {
            color: var(--muted);
            font-size: 0.9rem;
            text-align: center;
            margin-bottom: 1.75rem;
        }
        form {
            display: flex;
            flex-direction: column;
            gap: 1rem;
        }
        label {
            font-size: 0.85rem;
            font-weight: 600;
            color: var(--muted);
            text-transform: uppercase;
            letter-spacing: 0.05em;
        }
        input[type="text"] {
            width: 100%;
            padding: 0.85rem 1rem;
            border-radius: 10px;
            border: 1px solid var(--border);
            background-color: var(--bg);
            color: var(--text);
            font-size: 1.1rem;
            outline: none;
            transition: border-color 0.2s;
        }
        input[type="text"]:focus {
            border-color: var(--accent);
        }
        button {
            padding: 0.85rem 1.25rem;
            border-radius: 10px;
            border: none;
            background-color: var(--accent);
            color: #0f172a;
            font-size: 1rem;
            font-weight: 700;
            cursor: pointer;
            transition: background-color 0.2s, transform 0.1s;
        }
        button:hover {
            background-color: var(--accent-hover);
            color: #ffffff;
        }
        button:active {
            transform: scale(0.99);
        }
        .result-box {
            margin-top: 1.5rem;
            padding: 1.25rem;
            border-radius: 12px;
            border: 1px solid var(--success-border);
            background-color: var(--success-bg);
            text-align: center;
        }
        .result-box.error {
            border-color: var(--error-border);
            background-color: var(--error-bg);
            color: #fca5a5;
        }
        .result-type {
            font-size: 0.8rem;
            color: var(--muted);
            text-transform: uppercase;
            letter-spacing: 0.05em;
            margin-bottom: 0.5rem;
        }
        .result-value {
            font-size: 2rem;
            font-weight: 800;
            letter-spacing: 0.04em;
            color: #34d399;
        }
        .examples {
            margin-top: 1.75rem;
            padding-top: 1.25rem;
            border-top: 1px solid var(--border);
            font-size: 0.85rem;
            color: var(--muted);
            display: flex;
            justify-content: space-between;
            flex-wrap: wrap;
            gap: 0.5rem;
        }
        .examples a {
            color: var(--accent);
            text-decoration: none;
        }
        .examples a:hover {
            text-decoration: underline;
        }
    </style>
    <script>
        function getFavicon() {
		    let s = '';
			s += 'data:image/png;base64,';
            s += 'iVBORw0KGgoAAAANSUhEUgAAAgAAAAIACAYAAAD0eNT6AAAACXBIWXMAAA7DAAAOwwHHb6hkAAAAGXRFWHRTb2Z0d2FyZQB3d3cua';
            s += 'W5rc2NhcGUub3Jnm+48GgAAIABJREFUeJzt3XucXHV9//H358xuskm4KGi9FG0aV3ZmzmQNLgoYrOnvV1AQEBVEf8VWW35eWu0Fer';
            s += 'X9iZe22v600ottrVX0IVgsKAiSqNTLTxNBZEDInjOz2/2lqcVyiVC5JOxmd86nfyTQEAJkZ2fme87M6/l48A8kc17szM585ty+EgA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAYVjogCKbWLPm8NkVy98WumOQmNtDk2n6l73aXq1a/SU3f3qvtofHl2W6vt';
            s += 'FofCt0x+OpVau/5uYrQnf0G3PbMZmmnwzd0Y+GQgcU2eyKFavl2QdDdwwSl89L+itJ3qPtvUeu5/RiW3hikfRRSXkdAMzlH5JrOHR';
            s += 'Iv3H5DyQxAHRBFDqgyLIs45th7w1PrFlzWM+2Znpaz7aFJ+Sm3P6+rVu37nCJD/+uyPHzXnQMAEsQRewaDmF2xYqe/NzjOD5ELnbp';
            s += '5oTJcvv7Njc3l9u2wnOtGB8fXxU6ox8xACyBecQvfQBRq9WTn3tpYYHnN0dM+R24S6X8tvWD3bt38/PtAgaAJeDksDCyUqknP/fW0';
            s += 'BDPb4648rsrOMv4MtBNpR79zg8aBoAlMGcACMF6dO5Fr7aDg7TnfIxcvmfxXtBdnG/VHbn8ZSoK9/wek+xn3qNzL3q1HRwkVymO46';
            s += 'eEzjgQ9gZ2F+dbdQcDwFJwdmoYPTr3wjIGvLzJ63kZxpeBruJ8q+5gAFgSfumD6NG3LY8Y8PImr+dl5PkSxX7AHpbuYABYEl6UQfT';
            s += 'qeCvf6nInr+dl5PkSxX7AORbdwQDQprOlkqSnhu4YSNajN1u+deROXs/LyPMliv2A8626gwGgTVPj40eKn18Y3qPdrb3aDg5aXs/L';
            s += 'yPMlin2BQyxdwQdYmxZyejLSQOjVmwFvOrmT2/MyuGV0l+Vz8Cs6BoA2RVE+j0UOhF7dGpQ9APmTw13B3DK6FzjE0g0MAG3izl9hd';
            s += 'fvWoKtXrx6RdEg3t4E25PC8jLxemthnDt37O4kOYgBoE2elhtXtW4MecsghPL95lMO9Mnm9NLHfHHbYEIdZOowBoE1clxpWt28N2u';
            s += 'rRgkNYpByel5HXSxP7zcLCMn7OHcYA0CYzuUyt0B0DatbMurr2+pD7ckkPdnMb6A+Z2ZCkudAdfW5XKcs4BNBhFjqgyMbHx1e1Wq1';
            s += 'jLMsmPNKE3NZLviZ0Vx+6w6TNcm3xKKrv3Lnzpu3bt8/2YsNjY2PPLpVK66XsRFM0Ifk6SaxN3jt3mvRtubaY++atzeYtkrLQUfvb';
            s += 'sGHD0N133z1mlq2X7ES5JiRVQ3cV2KN+5+fm5r43MzPDkNVhDAAdNjY29uyhIZswjybcfUKm9eKGQYtxh1x1M6u7ZfVWS99pNpv3h';
            s += 'I562NlSKalWy+Y+4eYTe4eCYyStDN3WJ+4wabOb/7N7tCVN01SSh45qR6VSeVYU+bHm0YTk6116iXidHMgDkt0m982KfMuyuYUbbp';
            s += 'mZ2RE6ahAwAHTZ43xgvEjSstBtOfCgZLe6srq51d2snqZpEjpqsR759rfvc2z+Qi4NOxi2TeZbJN9cWvDrbpua+tfQRd3yOHsJKhq';
            s += 'k92FTS64pmeqWqZ7nvTqDYHBeeDkykIcO9vvF9yiqj4yMfLder8+HTuuGAw4F8glJA34c07ZJ+me5b1EUfTNJkh+ELgppYs2aw3ct';
            s += 'X/6iktmJe/cYnigpl0set8V0n7m+J9kWt6weRcObt27d+p+hs7AHA0BOvODoo3+ytSw6zt2Ok3Tc3m8Hxb0O3fSvkm6U/EapdOPIy';
            s += 'MjN9Xp9V+iskOI4Xma2MJ5lpQkzP3bvc1yT1NUTGoPZc5Ls95XpW272/7Is25ynwzl5tHdwXGvuJyjS8XL9jKSfCt11kOYl3eLyG8';
            s += 'z03SjKbti6dXpb6Cg8PgaAnDpbKjVqY7G3ohcr0vGSXiypKlcpdNsB3Lvngz660dxvHJ6fv5FjeAdn9erVI6tWrRpXlh3rpglzHSt';
            s += 'TVdJQ6LY2/YtcX8ikb83Pz2+emZm5P3RQUY2Pj69qLez+hmQvCt3yOP7dpevNdIOZf/fBB2dv7tXJuegMBoACqVQqx0em60N3PJp9';
            s += 'JUnTV4Su6CcTExMrZx/a+XnJivhzvVMWvTRJkpnQIUW2YcOGoR077rpKrleGbjmAH1uUnTQ5OXVT6BAsDfcBKJAh9zweL98dOqDf1';
            s += 'Ov1XYfd/+BrJG0O3dKGZ8qzr9dqteeEDimyHTvu+oucfvjvctkZfPj3BwYAIIeuv/32h0Zm506T/NbQLW14jmetTXEcHxE6pIiq1f';
            s += 'KFcv1K6I4D2O2ys9I0/XboEHQGAwCQU/Vt2+5baPmpkraHbmlDLM82xXFc3BNZA6hVq+ea7MLQHY9harns3DRNN4VOQecwAAA5NjU';
            s += '19R+y6CRJd4VuacOL5dlVo6Ojy0OHFEG1Wj3F5Rcrf+dmuWV6a5qml4cOQWcxAAA5lyTJjEXZaZIeCN3Shv+5fPnwP56tXF69khtr';
            s += 'y+UJk/+T8nj1h+mCyUbjE6Ez0HkMAEABTE5O3STLXqUiLjrjenWjWv5o6Iy8Gh8b++kssi8ph/f9cPm7kqTxkdAd6A4GAKAgkmTqG';
            s += '5nr9UVchdJlb61Wy38cuiNvyuXyka2haJOkZ4ZueQzTRWna/EDoDHQPAwBQII1G4yp3+9XQHe0w2btq1epvhe7IixOOOmpFyexquc';
            s += 'ZCt+zP5BcnSeP80B3oLgYAoGDSNP2YTO8O3dEOl/9ZrVL55dAdoZ0tle4/9NBLZHpJ6Jb9mfzSybR5ngq6CiMOHgMAUEBJ0ni/XEU';
            s += '8Nmse6WNxHJ8VOiSkRrX8EZleE7rjseya5StWvVmszjcQGACAgkoajQvk+nTojkVzleTZpbVa+eTQKSHUqtV3ueydoTsey76xc9eu';
            s += '1/XrCp14LAYAoLh8ZOXK/y2piDdnWeaZXVGrjR0bOqSX4rj8Bpf/UeiOA7hxodV6FYv5DBYGAKDA6vX6/MiKlWdJtiV0SxsO9SzaV';
            s += 'KvVKqFDeiGOx35Wbvm70Y9pqyw6ZWpqqoj3mcASMAAABVev13cNL1tW1HUDnubZwlcrlUpR1rxvy9pyea08+oKkvN0VcSbL9PIkSe';
            s += '4NHYLeYwAA+sD3v//9Hw8tZK9UIdcNsKMi03W1Wu0ZoUu6YXx89Kgs0kZJTwnd8mh+eyvzkxqNxh2hSxAGAwDQJ26dnv5hgdcNeL5';
            s += 'nC19Zt25dzj4kl2ZizZrDW63hjZIdFbrlUUw7LBo6udlsbg+dgnAYAIA+Uux1A+wF83NzV65evXokdEknrF69emR2ZPmX5FobuuVR';
            s += 'TPdlmV4xOTnZCJ2CsBgAgD6zZ92A6EwVcd0A04ZVK0c+t2HDhvwtirM40aqVI5+RdGLokP3scrfTG43GzaFDEB4DANCHkiT5elHXD';
            s += 'ZDsjLvvvit/Z8svQhxX/lyyvN3saLfLzkrT9NuhQ5APDABAnyr2ugE6t1Yt/0XojnbUKpXfluvXQ3c8iqnlsnPTNC3iPSPQJQwAQB';
            s += '/bs26AXxi6ox0ue2e1Wv790B2LUatUznHTB0N37Mct01vTNL08dAjyhQEA6HNJ0nyfTBeF7miHyf6kVq3+WuiOg7G2XH6Zmz6tvL2';
            s += 'vmi6YbDQ+EToD+ZOvFyqArkiSxvmFXDdAkss/UqtUzgnd8USq1WqcRXalcnajH5e/K0kaRVw0Cj3AAAAMhiKvGxC56TPVavWU0CEH';
            s += 'MjY29myTb5T01NAtj2K6KE2bHwidgfxiAAAGRMHXDRg2+RVxHOfqsrrR0dHDhkq2UdJzQ7fsy+QXJ0nj/NAdyDcGAGCA1Ov1Xa0se';
            s += '5WkNHRLG1ZK2ZfiOF4XOkSS4jheNrJs+POSvSB0y75Mfulk2jxPkoduQb4xAAADptls3jO00DpZ0r+Fblk01+Hy7NrxsbGfDlxiUv';
            s += 'YPLv1c4I79+NXLV6x6s6QsdAnyjwEAGEC3Tk//MHMVdd2AZ7dK0XWVSuVZoQJq1er/leuNobZ/YP71nbtmz6nX6/OhS1AMDADAgGo';
            s += '0Gv8ii06X9GDoljY8L4r0lbVr1/b8xLtapfJ2l1/Q6+0+ie8utPzM7du3z4YOQXEwAAADLEmS78miV6mI6wa41nprYeP4+PiqXm0y';
            s += 'juMzPNJf9Wp7B8W0VRadOjU1VcAFoBASAwAw4Iq8boBLx7da81eOjo52/fr7arX6Unn2OblK3d7WIsxkmV6eJMm9oUNQPAwAANRoN';
            s += 'K4yt3eE7miL66Tlw8MXq4vvZ7VarWLyqyTlaKliv72V+UmNRuOO0CUoJgYAAJKkyTT9O5e/J3RHW0xviOPKX3fjoSuVyrM8a22SdE';
            s += 'Q3Hr8tph0WDZ3cbDa3h05BcTEAAHhEmjbfW9R1A+R6e61afU8nH3JsbOzQyHStpJ/q5OMuiem+LNMrJicnG6FTUGwMAAAeJUkaF8h';
            s += '0WeiOdrj8wjgud+QOeBMTE8NDUXSFpGM68XgdssvdTm80GjeHDkHxMQAA2F82MrLyFyT/cuiQtrh9qFqtvnmJj2Kzu3Z9XKaTO9LU';
            s += 'Gbtddlaapt8OHYL+wAAA4DH2rBuw6rVyfSd0SxvMzD9eq5Vf0+4DxNXqn8j0i52MWhJTy2XnpmlaxMWckFMMAAAOqF6v72q5nyGpe';
            s += 'MeaXSV3u6RSqfzMYv9qHJffIvnvdSOrTW6Z3pqm6eWhQ9BfGAAAPK696wacpGKuG7AiMl1TqVReeLB/pVYrnya3j3Yza9FMF0w2Gp';
            s += '8InYH+wwAA4An997oBfnfoljYcFkX68vjY2NiT/cE4jl/smV0maagHXQfF5e9KksZHQnegPzEAAHhSe9YNKJ2mIq4b4Hp6qxRdF8f';
            s += 'xcx/vj9RqtefJW9dI6tlthZ+U6aI0bX4gdAb6FwMAgINS6HUDpOfIs43lcvnI/f/DMaOjT99zox/7iRBhB2Lyi5Ok0ZHLGYHHk5td';
            s += 'XQDyL0mSr8eVyptkulTF+wIRlyK7tlwu/8LwcLYgSfPz0dDukn1WrueHjnuYyS+dTJvnSfLQLehvDAAAFiVpNC6rVSpPddPfhG5pw';
            s += '3GlyKay1p71fEqRcvYx61cvX7HqzZKy0CXof0Wb4AHkwGSj8bcme2/ojv7iX9+5a/acer0+H7oEg4EBAEBbJtP0PTL9ReiOPvHdhZ';
            s += 'afuX379tnQIRgcDAAA2pYkjfNl+lzojkIzbZVFp05NTT0QOgWDhQEAwFJkIyMr31jYdQPCm8kyvTxJkntDh2DwMAAAWJKCrxsQkN/';
            s += 'eyvykRqNxR+gSDCYGAABLVuh1A0Iw7bBo6ORms7k9dAoGFwMAgI5oNpv3lIbmT1YR1w3oJdN9WaZXTE5OMiwhKAYAAB1z220ztxd4';
            s += '3YBe2OVupzcajZtDhwAMAAA6au+6AaeriOsGdNdul52Vpum3Q4cAEgMAgC5IkuRGl52pYq4b0HmmlsvOTdN0U+gU4GEMAAC6Ik3Tr';
            s += '8n1JnFbW7dMb03T9PLQIcC+GAAAdE3SaFxmrneE7gjKdMFko/GJ0BnA/hgAAHTVZKPxt5K9L3RHCC5/V5I0PhK6AzgQBgAAXZek6Y';
            s += 'UDt26A6aI0bX4gdAbweBgAAPREkjTOd+mfQnf0gskvTpLG+aE7gCfCAACgVzKz6I2SfSV0SDeZ/NLJtHmeJA/dAjwRBgAAPTMyMuJ';
            s += 'yt9AdXWNqtdw+KK58QAEwAADoFZt96KG/l+nk0CFd4ypF5pviOH5u6BTgyTAAAOiJuFL5gORvCt3RfXaUPNsYx/ERoUuAJ8IAAKDr';
            s += 'atXq22T63dAdPRSbZ9eOj4+vCh0CPB4GAABdFcfxGW7+16E7es2l41vz85dt2LBhKHQLcCAMAAC6plKp/Iw8+5xcpdAtQZhO27Hjr';
            s += 'k9K6t8TH1FYDAAAuiKO42pkukrSSOiWoFxvjOPKQN4JEfnGAACg48bGxp4tzzZKemrollxw/WGtUvn10BnAvhgAAHTU6OjoYUMl2y';
            s += 'jpp0K35Imb/rxarb4udAfwMAYAAB0Tx/GykWXDn5fsBaFbcigy+WdqtXL/3gcBhcIAAKBTIvPsEpd+LnRIji3zzK6oVCovDB0CMAA';
            s += 'A6Ig4rnzYpbNDdxTAoVGkL5fL5aNDh2CwMQAAWLK4UvkduX4jdEdhuJ5eiqJNcRw/M3QKBhcDAIAliSuV18vEuveL5muUZV9Zt27d';
            s += 'U0KXYDAxAABoWxyP/axMnxLvJe0xjc/v3v2F0dHR5aFTMHj4pQXQlrXl8lp59AVJfHgtif/s8uXDnxbvx+gxXnAAFq1cLq/OIvuKJ';
            s += 'HZfd4LrnDiuDNx6CQiLAQDAopTL5SNLUbRJ0rNCt0iSTNfJ/K17/3mnpP8MndQW19tr1eq7QmdgcLBKFYCDdsJRR624P4q+KHk5dM';
            s += 'te6chDc2fXt2277+F/UalUbopM/yypcEvxuvyPapXKXZONxidCt6D/sQcAwEE5Wyrdf+ihl0i+PnTLXj+KSq3T9/3wl6RGo3GDzN8';
            s += 'gaSFQ11KYR/pYrVZ+TegQ9D8GAAAHJa1WL5IpLx9Ms1HmZ2zdOr3tQP8xSZrXyPxXeh3VEa6Su11SrVZfGjoF/Y0BAMCTiuPyuyV/';
            s += 'R+iOvdxl521tNq9/oj+UJM2Py/zCXkV1lGuFmV8TxzFrKqBrGAAAPKFatXqu3N4TuuNhJntfmqaXHsyfTZLm+1z+l91u6grX4VJ2b';
            s += 'aVSYVVFdAUDAIDHValUTnX5xZIsdMsefsVkmr53MX8jTZu/adLl3SrqKtdPRqbrxsfHfyJ0CvoPAwCAA6rVxo6NTJ9TXq4WMtVHVq';
            s += 'z6RUm+yL+ZuUXnynRdN7J64PmthflrxsfHC3dVA/KNAQDAY9Rqted5Fn1J0iGhW/b6j6H51qvq9fqudv5ykiS75+bmz5J0S4e7euX';
            s += 'Frdb85zZs2JCPYQx9gQEAwKMcMzr6dM9amyQ9I3TLXg/KolNvnZ7+4VIeZGZm5v7M9UpJ2zuT1WOuV/7o7js/pdwcjkHRMQAAeMTE';
            s += 'xMTK+WXDV0t6fuiWvTKXnZskya2deLBGo3GHLDpJ0l2deLxec9nPx5UKKy+iIxgAAEiSJiYmhmcf2vl5l44P3fII899O0/SLnXzIJ';
            s += 'ElmLMpOk/RgJx+3Z0y/G8fl80NnoPgYAABIks09tPNjkr0idMjDTH5xkjT/vBuPPTk5dZPLzpS0uxuP33VuH4rj8i+GzkCxMQAAUK';
            s += '1a/WOXvTl0x8NM+pZb6W3d3Eaapl+T+ZslZd3cTpeY3D4ex3FuBjYUDwMAMOCq1epbXf77oTv+m23bvdB6bZIkXf92niTNz5rsd7u';
            s += '9nS4ZlmefX1sunxA6BMXEAAAMsDgun27mHw3dsY97W1l2yvT09I96tcHJNP2QyT7cq+112MossqvHx8bGQoegeBgAgAFVrVaPk9tl';
            s += 'cpVCt+w177LXNZvN6V5veDJNf1uyT/V6ux3ytFYpuq5Wqz0ndAiKhQEAGEBxHFdNvlHSytAtDzPZr6Vp+rVAm/eRFSveIvmXA21/q';
            s += 'Z6jrLVx7dq1Tw0dguJgAAAGzNjY2LPl2UZJR4RueZjJPjyZpn8XsqFer8+PrFj1WpmecJXBvHKplmULV65evXokdAuKgQEAGCCjo6';
            s += 'OHDZWiayXlaYW5TZU0zcWJePV6fdf8fOsMmaZCt7TF9bJVK0e4ZTAOCgMAMCDiOF62fPnwFZLWhW7ZRzoyO/eGy6VW6JCHTU9P/6i';
            s += '0kJ0i6Y7QLe2xM3bcfXeeTuxETjEAAIPBpOwf5DopdMg+7pRFp9S3bbsvdMj+bpua+tco85dL+nHolvb4W6rV8oWhK5BvDADAAIgr';
            s += 'lQ/L9cbQHfuYzVyvTpLkB6FDHs/WZnOrRf5qSbOhW9phsvdUq9V3hu5AfjEAAH2uVq3+lky/GbpjH+6y8xqNxg2hQ57M5GTzmy57v';
            s += 'Sw/hygWw+QXxXF8VugO5BMDANDH4krl9S7/09Ad+3L5e9M0vTR0x8FK0/SL5vaO0B1tiuTZpZVK5edChyB/GACAPlWrlTfI9Cnl6P';
            s += 'fcpMvTtPm+0B2LNZmmfyfTH4XuaNOyyPT5arV6TOgQ5Etu3hgAdE6lUql5ZldKWh665RGum5avWPkmSR46pR1J0ni3TP8QuqNNh5n';
            s += '82vGxsZ8OHYL8YAAA+sz4+OhRkWmjpKeEbnmE6YdDrdaZ9Xp9V+iUJfBq0nibXF8IHdKmZ+29ZfAzQocgHxgAgD5SLpePbC0Mf1VS';
            s += 'nu4L/6AUvfLW6ekfhg5Zqsul1mEPPHCupG+HbmnT87zV+lIcx4eEDkF4DABAnzjhqKNWlCK7SlIldMs+Mln080mS3Bo6pFOuv/32h';
            s += '0Zm506XvJj/T6Zj5a0vjo6O5ufwEIJgAAD6wNlS6f5DD71E0omhWx7F9FtJklwdOqPT6tu23Te0kL1S0r+FbmmP/Y/lw8MXi8+Agc';
            s += 'aTD/SBRrX8EZleE7pjXy59MkkaHwnd0S23Tk//UBadKune0C1tMb0hrlT+MnQGwmEAAAourlT+0GW5uuObSd8yi94euqPbkiRJZdE';
            s += 'pknaGbmmL6VfjSuV3QmcgDAYAoMCq1erPy5Sz6+pt2+6F1muTJNkduqQXkiS50VznSFoI3dIW0wdr1eovhc5A7zEAAAVVrVZPMfmn';
            s += 'JFnoln3c28qyU6anp38UOqSXJhuNa032ZhXzHgfm5n9fqVTODB2C3mIAAAqoVhs71uT/JClP677Pu+x1zWZzOnRICJNpeonJ/jB0R';
            s += '1tcpSjSZ+N4bH3oFPQOAwBQMGvXHr3Gs+hLknJ1LbfL3pmm6ddCd4Q0maZ/ItNFoTva4lohj75Yq9XydBkpuogBACiQo48++mlZq7';
            s += 'RJUq7u5ubyD6Vp+rHQHXmQJI3zZfpM6I42HenZwlfjOH5u6BB0HwMAUBATExMrh4dLV0s6OnTLfjbFafP3QkfkiEvReXJ9NXRIe+w';
            s += 'oebYxjuMjQpeguxgAgAI4WyrNPrTrs3KdELplP8nc7vnXXy61QofkSZIkuxey7CyTbg7d0qZYnm0cHx9fFToE3cMAAOSfJdXK30t6';
            s += 'VeiQ/dwpi06dmZm5P3RIHk1NTT0wvHv+FZKKelLkca35+cs2bNiQpxNN0UEMAEDOxXHl/Sbl7Trt2cz16iRJfhA6JM9umZnZYVHpV';
            s += 'El3hW5pi+m0HTvu+qTydakpOoQBAMixOC6/Ra4/CN2xH5f5LzcajRtChxTB5OTk/7coO1mm+0K3tMX1xjiuvD90BjqPAQDIqTguny';
            s += '63j4bueAzz9yRJ87OhM4pkcnLqNil7taS50C1tcf1BXKn8RugMdBYDAJBD1Wr1OLn9o/J1ox+ZdHmSNPk22IYkmfqGXG+SlIVuaYv';
            s += 'pw9Vq9XWhM9A5DABAzsRxPGrm10jK1xnYrpuWr1j5JhXzdre5kDQal8mVq4WbFiEy+WdqtfLJoUPQGQwAQI6MjY09W55dJ9fTQ7fs';
            s += '59+sVDqtXq/vCh1SdEmj8Tcy/VnojjYt88yuqFQqLwwdgqVjAAByYnR09LChUnStpNWhW/bzgEXZGZOTk8U8kz2HkqTxey59MnRHm';
            s += 'w6NIn25XC7n7YZUWCQGACAHJiYmhpcvH75C0rrQLfvJZNG5e05iQwd5nDbeYtJVoUPa4np6KYo2xXH8zNApaB8DABCezc7u+oRcJ4';
            s += 'UOeQzXBUmSXB06ox9dLrUOvf+B/yXXd0K3tMfXSNlX161b95TQJWgPAwAQWFytfkiuN4bu2J9Ln0wajWKubFcQ199++0Mt9zMkNUK';
            s += '3tMW1dn5u7srR0dHloVOweAwAQEBxpfIrkp8fumN/Jn3LLHp76I5B0Gw27ykNzZ8s6d9Dt7TFtGFk2fBlZ0ul0ClYHAYAIJBapXKO';
            s += 'TH8VuuMxTFNWGjozSZLdoVMGxW23zdzuslMk/Wfolna4dGZSrfx16A4sDgMAEMDacvllbvq08vc7eG+r5Wds3bq1kB9ERZamaZK5T';
            s += 'pVUyEstTXpbrVLJ222r8QTy9uYD9L1KpVLLIrtSUt6Om87LorObzWZRV68rvEajcYPMXy9pIXRLO9z0/rhSOS90Bw4OA0BBvODoo3';
            s += '8yK+lloTsey49aWy6fwElAT65Wqz2jUqmcGUX6sqSnhu7Zn0nXSrqTY7lhJUnzGpe9I3RHm0ymv43j+IzQIXhyLPGYQxMTE8Ozs7P';
            s += 'HWJad4JGOl2u9pOeE7noSczLdrEw3uNn1Q0O7r7/ttpnbQ0eFsmHDhqF77rzzBVlJJ5jreFd0wp7Lpgphl0y3KtPNJt2Smd28YsWK';
            s += 'yXq9Ph86bBCMjY0dGkXRcZHpIklx6J62mB5y9//jblvm5+dvmZmZKeYiSH2OASAHJtasOXzX8uUvKpmdKPl6l14iaWXorg64Q666I';
            s += 'm2Woi07d+68afv27bOho7ph3+fQ3ScU6aVyHR66q4MWJE3dw5d0AAAGT0lEQVTLVLdMdY+ieqlUuuW2227bGTqs6CqVyrOiyI9VZu';
            s += 'u15z3gRZKWhe7qoD2vHdlmuW9xs3qapqlYUyI4BoAeO1sqJdVq2dwnZLZe8hMlVTQYz8WCTLe6+xZzq0dDrc1bt05vCx21WAP+HP4';
            s += '3U0uuKZMSyVK3rN5q6TvNZvOe0Gl59TivnWrorgDul2yr3Dcr8i3z89n109PTPwodNWgG6w0rgNHR0cOGh4df/Mg3Q9N65fD4b0C5';
            s += '30tQq9We4b7wYvNook+/3XfaHXLVzazultXNhm4c1HUEJiYmVs7Ozr5QytYr04kyvUTSEaG7cuoOkzbLtcWjqD43N/c9Dh10FwNAh';
            s += '61de/SabKF0optPmNl6uY4RJ1suxqP2EuzdXZj0auOPfEOzbL1kJ8o1oUH8dt95jwwFmZRISnv5vPbKnnvjt160z+78Y5W/qz2KYl';
            s += '6m20K9FwwC3tSWII7jQySt22e6P0HSkaG7+tAjHx4t981PeeCBLdfffvtDnXjgfb/d99n5F0XwY8kSV1bf5w2+UMeGHx74B/pQUG/';
            s += 'dKddND+9diqLhzdyzon28UNsUx+V3y+1C8e0+hDmXnZOm6ReX8iC1auVKl87sVBQ64sdRqTWR93NDRkdHD1u+bHi7OJwXlqkl+fuS';
            s += 'pPm+0ClFxIfX0vDzC2O5pCXfptblPH/58xSzkQdDRzyZmZmZByUdGrpj4LlKkhVmj1He8AbYJstsR+iGQRZFraX//I3nMIf8iCOOu';
            s += 'Dd0xEHIJC9CZ98z5/e4XQwAbfIo4kUXUKvVgZ8/bxx5dO83v/nNgtwGl9dPHrhlPA9tYgBoU9TqwDdQtG3lypUd2APAG0f+FOhD1V';
            s += 'Wc1j6WsTe2bQwAbcpKJV504eyq1+tLXjGNwzh55IV5TswYAPKgxHtx2xgA2rRsbo4XXTgd+dlzGCeHCvSt2hkAcmH37t08D21iAGj';
            s += 'T6MzMvXsuQUHPdehDgsM4+WNWoD0AnEMSnqn1gulp7gPQJgaANl0uteTihRdCh755cRgnf7xAV2Z4gYaVPnbv5eKLWLsYAJaGN4AQ';
            s += 'OjQAHHbffTx/OVOkb9VeoNa+VaBDRnnEALAExgAQRKc+JPbeTpjlbHOkSJd0mXEIKTjOw1gSBoAl8CJdstRHOrzrlecwR4p0SVeWc';
            s += 'RJpcM5hmKVgAFgCL9AlS/2ks7uJeQ7zJCrQlRlcfpYDBTpnJI8YAJbAOP4URCd3Ext7cXJlYWGhMM/H0572tHskZaE7BhrnYSwJA8';
            s += 'ASFOmM5X7Syd3EzhCXK61W657QDQdr7y2Lfxy6Y6AV6JyRPGIAWALj+FMQndz1yqVcOWK6b2ZmZi50xqJwElpQ3M1zaRgAloA9AGH';
            s += 'Mzs527hAAuxDzo4h7Y4rY3Ee4m+fSMAAsQUeWpMVi7Z6ZmXmgUw/GEJcjRfw2XcTmPsLdPJdmKHRAkQ0NrfjB/Nzcn4buGCiRdkry';
            s += 'Dj7ijXLxHOaAyaZDNyxe9Fl5VsDu/lAaGfn30A0AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
            s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAGDx/guDgo19R1mGBgA';
            s += 'AAABJRU5ErkJggg==';
            return s;
        }
        function setFavicon() {
            let type = 'image/png'
            let link = document.querySelector('link[rel~="icon"]');
            if (!link) {
                link = document.createElement('link');
                link.rel = 'icon';
                document.head.appendChild(link);
            }
            link.type = type;
            link.href = getFavicon();
        }			
	</script>
</head>
<body>
    <script>setFavicon();</script>
    <div class="container">
        <h1>Roman &harr; Natural Converter</h1>
        <p class="subtitle">Enter a natural number (1–3999) or a Roman numeral (I–MMMCMXCIX)</p>

        <form method="GET" action="">
            <label for="value">Value to Convert</label>
            <input
                type="text"
                id="value"
                name="value"
                placeholder="e.g. 2026 or MMXXVI"
                value="<?= htmlspecialchars((string) ($rawValue ?? ''), ENT_QUOTES, 'UTF-8') ?>"
                autofocus
                required
            >
            <button type="submit">Convert</button>
        </form>

        <?php if ($result !== null): ?>
            <?php if ($result['error'] !== null): ?>
                <div class="result-box error">
                    <?= htmlspecialchars($result['error'], ENT_QUOTES, 'UTF-8') ?>
                </div>
            <?php else: ?>
                <div class="result-box">
                    <div class="result-type"><?= htmlspecialchars($result['type'], ENT_QUOTES, 'UTF-8') ?></div>
                    <div class="result-value">
                        <?= htmlspecialchars($result['input'], ENT_QUOTES, 'UTF-8') ?> = <?= htmlspecialchars($result['output'], ENT_QUOTES, 'UTF-8') ?>
                    </div>
                </div>
            <?php endif; ?>
        <?php endif; ?>

        <div class="examples">
            <span>Try examples:</span>
            <a href="?value=2026">2026</a>
            <a href="?value=MCMXCIV">MCMXCIV</a>
            <a href="?value=3999">3999</a>
            <a href="?value=XLII">XLII</a>
        </div>
    </div>
</body>
</html>
