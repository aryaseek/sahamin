(function () {
    'use strict';

    var COLOR_UP = '#2ecc8f';
    var COLOR_DOWN = '#ff6b6b';
    var COLOR_TEXT = '#8b949e';
    var COLOR_GRID = '#262d38';

    // ---------- state ----------
    var allStocks = [];
    var selectedCode = null;
    var requestId = 0;      // buat ngabaikan response lama kalau user klik cepat
    var candles = [];       // data candle aktif
    var volumeByTime = {};  // time -> volume

    // ---------- elemen ----------
    var $ = function (id) { return document.getElementById(id); };
    var elSearch = $('search');
    var elList = $('stock-list');
    var elMeta = $('list-meta');
    var elOverlay = $('overlay');

    // ---------- helper ----------
    var nf = new Intl.NumberFormat('en-US');

    function fmt(n) { return nf.format(n); }

    // Jaga-jaga kalau backend kirim "Date" bukan "date"
    function pick(row, key) {
        if (row[key] !== undefined) return row[key];
        var cap = key.charAt(0).toUpperCase() + key.slice(1);
        return row[cap];
    }

    function showOverlay(msg) {
        elOverlay.textContent = msg;
        elOverlay.classList.add('show');
    }
    function hideOverlay() { elOverlay.classList.remove('show'); }

    function setLine(id, label, value) {
        var el = $(id);
        el.textContent = label + ' ';
        var b = document.createElement('b');
        b.textContent = value;
        el.appendChild(b);
    }

    // ---------- chart ----------
    var chart = LightweightCharts.createChart($('chart'), {
        autoSize: true,
        layout: {
            background: { type: 'solid', color: '#161b22' },
            textColor: COLOR_TEXT,
            fontFamily: 'Inter, system-ui, sans-serif'
        },
        grid: {
            vertLines: { color: COLOR_GRID },
            horzLines: { color: COLOR_GRID }
        },
        rightPriceScale: { borderColor: COLOR_GRID },
        timeScale: { borderColor: COLOR_GRID, timeVisible: false },
        crosshair: { mode: LightweightCharts.CrosshairMode.Normal }
    });

    var candleSeries = chart.addCandlestickSeries({
        upColor: COLOR_UP,
        downColor: COLOR_DOWN,
        borderUpColor: COLOR_UP,
        borderDownColor: COLOR_DOWN,
        wickUpColor: COLOR_UP,
        wickDownColor: COLOR_DOWN
    });
    candleSeries.priceScale().applyOptions({ scaleMargins: { top: 0.08, bottom: 0.28 } });

    var volumeSeries = chart.addHistogramSeries({
        priceFormat: { type: 'volume' },
        priceScaleId: 'vol'
    });
    chart.priceScale('vol').applyOptions({ scaleMargins: { top: 0.8, bottom: 0 } });

    chart.subscribeCrosshairMove(function (param) {
        if (!candles.length) return;
        var c = param.time ? param.seriesData.get(candleSeries) : null;
        if (c) {
            showOhlc(c, param.time);
        } else {
            var last = candles[candles.length - 1];
            showOhlc(last, last.time);
        }
    });

    function showOhlc(c, time) {
        setLine('o-date', 'Tgl', String(time));
        setLine('o-open', 'O', fmt(c.open));
        setLine('o-high', 'H', fmt(c.high));
        setLine('o-low', 'L', fmt(c.low));
        setLine('o-close', 'C', fmt(c.close));
        setLine('o-vol', 'Vol', fmt(volumeByTime[time] || 0) + ' lot');
    }

    function resetHeader(stock) {
        $('h-code').textContent = stock ? stock.code : '-';
        $('h-sub').textContent = stock
            ? stock.name + (stock.sector ? ' · ' + stock.sector : '')
            : 'Pilih saham di sebelah kiri';
        $('h-price').textContent = '-';
        var ch = $('h-change');
        ch.textContent = '';
        ch.className = 'change';
        ['o-date', 'o-open', 'o-high', 'o-low', 'o-close', 'o-vol'].forEach(function (id) {
            var labels = { 'o-date': 'Tgl', 'o-open': 'O', 'o-high': 'H', 'o-low': 'L', 'o-close': 'C', 'o-vol': 'Vol' };
            setLine(id, labels[id], '-');
        });
    }

    function showPriceHeader() {
        var last = candles[candles.length - 1];
        $('h-price').textContent = fmt(last.close);
        var ch = $('h-change');
        if (candles.length < 2) {
            ch.textContent = '';
            ch.className = 'change';
            return;
        }
        var prev = candles[candles.length - 2].close;
        var diff = last.close - prev;
        var pct = prev ? (diff / prev) * 100 : 0;
        var sign = diff > 0 ? '+' : '';
        ch.textContent = sign + fmt(diff) + ' (' + sign + pct.toFixed(2) + '%)';
        ch.className = 'change ' + (diff > 0 ? 'up' : diff < 0 ? 'down' : '');
    }

    function clearChart() {
        candles = [];
        volumeByTime = {};
        candleSeries.setData([]);
        volumeSeries.setData([]);
    }



    function loadPrices(stock) {
        console.log('loadPrices', stock)
        var myRequest = ++requestId;
        clearChart();
        resetHeader(stock);
        showOverlay('Memuat data harga…');

        fetch('/api/stocks/' + encodeURIComponent(stock.code) + '/prices')
            .then(function (res) {
                if (!res.ok) throw new Error('HTTP ' + res.status);
                return res.json();
            })
            .then(function (data) {
                console.log('data', data)
                if (myRequest !== requestId) {
                    return
                };   // response basi, abaikan

                var rows = data.map(d => {
                    return {
                        time: String(d.date).slice(0, 10),
                        open: d.open,
                        high: d.high,
                        low: d.low,
                        close: d.close,
                        volume: d.volume
                    }
                })

                if (!rows.length) {
                    showOverlay('Belum ada data harga');
                    return;
                }

                candles = rows.map(function (r) {
                    return { time: r.time, open: r.open, high: r.high, low: r.low, close: r.close };
                });
                volumeByTime = {};
                var vols = rows.map(function (r) {
                    volumeByTime[r.time] = r.volume;
                    return {
                        time: r.time,
                        value: r.volume,
                        color: r.close >= r.open ? 'rgba(46, 204, 143, 0.5)' : 'rgba(255, 107, 107, 0.5)'
                    };
                });
                console.log('candles', candles);
                candleSeries.setData(candles);
                volumeSeries.setData(vols);
                chart.timeScale().fitContent();
                hideOverlay();
                showPriceHeader();
                showOhlc(candles[candles.length - 1], candles[candles.length - 1].time);
            })
            .catch(function (err) {
                if (myRequest !== requestId) return;
                showOverlay('Gagal memuat harga (' + err.message + ')');
            });
    }

    // ---------- list saham ----------
    function selectStock(code) {
        console.log('selectStock', code)
        var stock = allStocks.find(function (s) { return s.code === code; });
        if (!stock) return;
        selectedCode = code;
        markSelected();
        loadPrices(stock);
    }

    function markSelected() {
        var items = elList.querySelectorAll('.stock-item');
        items.forEach(function (el) {
            if (el.dataset.code === selectedCode) {
                el.setAttribute('aria-current', 'true');
            } else {
                el.removeAttribute('aria-current');
            }
        });
    }

    function renderList() {
        var q = elSearch.value.trim().toLowerCase();
        var filtered = allStocks.filter(function (s) {
            return !q || s.code.toLowerCase().indexOf(q) !== -1 || s.name.toLowerCase().indexOf(q) !== -1;
        });

        elMeta.textContent = filtered.length + ' dari ' + allStocks.length + ' saham';
        elList.textContent = '';

        if (!filtered.length) {
            var empty = document.createElement('div');
            empty.className = 'list-empty';
            empty.textContent = 'Tidak ada saham yang cocok.';
            elList.appendChild(empty);
            return;
        }

        var frag = document.createDocumentFragment();
        filtered.forEach(function (s) {
            var btn = document.createElement('button');
            btn.type = 'button';
            btn.className = 'stock-item';
            btn.dataset.code = s.code;

            var text = document.createElement('span');
            text.className = 'stock-text';
            var code = document.createElement('span');
            code.className = 'stock-code';
            code.textContent = s.code;
            var name = document.createElement('span');
            name.className = 'stock-name';
            name.textContent = s.name;
            text.appendChild(code);
            text.appendChild(name);

            var dot = document.createElement('span');
            dot.className = 'dot' + (s.hasPrices ? ' has' : '');
            dot.title = s.hasPrices ? 'Ada data harga' : 'Belum ada data harga';

            btn.appendChild(text);
            btn.appendChild(dot);
            frag.appendChild(btn);
        });
        elList.appendChild(frag);
        markSelected();
    }

    elList.addEventListener('click', function (e) {
        var btn = e.target.closest('.stock-item');
        if (btn) selectStock(btn.dataset.code);
    });

    elSearch.addEventListener('input', renderList);

    // ---------- start ----------
    function init() {
        resetHeader(null);
        showOverlay('Pilih saham untuk menampilkan chart');

        fetch('/api/stocks')
            .then(function (res) {
                if (!res.ok) throw new Error('HTTP ' + res.status);
                return res.json();
            })
            .then(function (data) {
                allStocks = data ?? [];
                renderList();
                if (!allStocks.length) return;
                var first = allStocks.find(function (s) { return s.hasPrices; }) || allStocks[0];
                selectStock(first.code);
            })
            .catch(function (err) {
                elMeta.textContent = '';
                elList.textContent = '';
                var msg = document.createElement('div');
                msg.className = 'list-empty';
                msg.textContent = 'Gagal memuat daftar saham (' + err.message + ')';
                elList.appendChild(msg);
            });
    }

    init();
})();