/**
 * 将 API 返回的 JSON 转为结构化表格 HTML
 */
(function () {
  var LABELS = {
    valid_ip_count: '有效 IP 数',
    cidr_count: 'CIDR 数',
    ip_count: 'IP 数',
    input_count: '输入数量',
    mode: '模式',
    merge_ratio: '合并比',
    rule_limit_exceeded: '规则数超限',
    contained: '是否包含',
    ip: 'IP',
    matched_cidr: '匹配 CIDR',
    op: '运算类型',
    output_cidr_count: '输出 CIDR 数',
    input_cidr_count: '输入 CIDR 数',
    total_ips: '总 IP 数',
    asn_count: 'ASN 数',
    total_cidrs: '总 CIDR 数',
    matched_count: '匹配数',
    output_count: '输出数',
    count: '数量',
    total_ipv4_prefixes: 'IPv4 前缀总数',
    asn: 'ASN',
    org: '机构',
    country: '国家',
    country_code: '国家代码',
    city: '城市',
    isp: 'ISP',
    ok: '成功',
    percent: '占比',
    sample_ips: '示例 IP',
    ips: 'IP 地址',
    cidrs: 'CIDR 列表',
    ipv4_count: 'IPv4 前缀数',
    ipv4_prefixes: 'IPv4 前缀',
    query: '查询 IP',
    status: '状态',
    as: 'AS 号',
    asname: 'AS 名称',
    message: '消息',
    error: '错误',
    stats: '统计',
    mobile: '移动网络',
    proxy: '代理',
    hosting: '托管',
    note: '备注'
  };

  function label(key) {
    return LABELS[key] || key;
  }

  function escapeHtml(s) {
    if (s === undefined || s === null) return '';
    return String(s)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function arrToRows(arr, colName) {
    if (!arr || !arr.length) return '';
    var h = '<thead><tr><th>' + escapeHtml(label(colName) || colName) + '</th></tr></thead><tbody>';
    for (var i = 0; i < arr.length; i++) {
      h += '<tr><td>' + escapeHtml(arr[i]) + '</td></tr>';
    }
    return h + '</tbody>';
  }

  function objArrToTable(arr, skipKeys) {
    skipKeys = skipKeys || {};
    if (!arr || !arr.length) return '';
    var keys = [];
    for (var k in arr[0]) {
      if (arr[0].hasOwnProperty(k) && !skipKeys[k]) keys.push(k);
    }
    var h = '<thead><tr>';
    for (var i = 0; i < keys.length; i++) {
      h += '<th>' + escapeHtml(label(keys[i])) + '</th>';
    }
    h += '</tr></thead><tbody>';
    for (var r = 0; r < arr.length; r++) {
      h += '<tr>';
      for (var j = 0; j < keys.length; j++) {
        var val = arr[r][keys[j]];
        if (Array.isArray(val)) val = val.join(', ');
        else if (val !== null && typeof val === 'object') val = JSON.stringify(val);
        else if (val === undefined) val = '';
        h += '<td>' + escapeHtml(String(val)) + '</td>';
      }
      h += '</tr>';
    }
    return h + '</tbody>';
  }

  function keyValueTable(obj, keysOrder) {
    var keys = keysOrder || Object.keys(obj);
    var h = '<thead><tr><th>项</th><th>值</th></tr></thead><tbody>';
    for (var i = 0; i < keys.length; i++) {
      var k = keys[i];
      if (!obj.hasOwnProperty(k)) continue;
      var v = obj[k];
      if (Array.isArray(v)) v = v.join(', ');
      else if (v !== null && typeof v === 'object') v = JSON.stringify(v);
      h += '<tr><td>' + escapeHtml(label(k)) + '</td><td>' + escapeHtml(String(v)) + '</td></tr>';
    }
    return h + '</tbody>';
  }

  function pair(summary, table) {
    return { summary: summary || '', table: table || '' };
  }

  window.renderResultTable = function (data) {
    if (!data || typeof data !== 'object') return pair('', '');

    if (data.top_asns && Array.isArray(data.top_asns) && data.top_asns.length > 0) {
      var rows = data.top_asns.map(function (g) {
        return {
          asn: g.asn,
          count: g.count,
          country: g.country,
          org: g.org,
          percent: g.percent != null ? g.percent + '%' : '',
          sample_ips: Array.isArray(g.sample_ips) ? g.sample_ips.join(', ') : ''
        };
      });
      return pair('<div class="result-summary">总 IP: ' + (data.total_ips || '') + '，ASN 数: ' + (data.asn_count || '') + '</div>', '<div class="table-wrap"><table>' + objArrToTable(rows) + '</table></div>');
    }

    if (data.groups && Array.isArray(data.groups) && data.groups.length > 0) {
      var groupRows = data.groups.map(function (g) {
        return {
          asn: g.asn,
          country: g.country,
          org: g.org,
          ip_count: g.ip_count,
          cidr_count: g.cidr_count,
          cidrs: Array.isArray(g.cidrs) ? g.cidrs.join(', ') : ''
        };
      });
      return pair('<div class="result-summary">总 IP: ' + (data.total_ips || '') + '，总 CIDR: ' + (data.total_cidrs || '') + '</div>', '<div class="table-wrap"><table>' + objArrToTable(groupRows) + '</table></div>');
    }

    if (data.results && Array.isArray(data.results) && data.results.length > 0 && data.results[0].ipv4_prefixes) {
      var sum = '<div class="result-summary">ASN 数: ' + data.count + '，IPv4 前缀总数: ' + (data.total_ipv4_prefixes || '') + '</div>';
      var tbl = '';
      for (var i = 0; i < data.results.length; i++) {
        var r = data.results[i];
        sum += '<div class="result-summary">' + escapeHtml(r.asn) + ' (ok: ' + r.ok + ', IPv4 数: ' + (r.ipv4_count || 0) + ')</div>';
        if (r.ipv4_prefixes && r.ipv4_prefixes.length) {
          tbl += '<div class="table-wrap"><table>' + arrToRows(r.ipv4_prefixes, 'ipv4_prefixes') + '</table></div>';
        }
      }
      return pair(sum, tbl);
    }

    if (data.contained !== undefined) {
      return pair('', '<div class="table-wrap"><table>' + keyValueTable(data, ['ip', 'contained', 'matched_cidr']) + '</table></div>');
    }

    if (data.cidrs && Array.isArray(data.cidrs)) {
      var sum2 = '<div class="result-summary">';
      if (data.input_count !== undefined) sum2 += '输入: ' + data.input_count + '，';
      if (data.valid_ip_count !== undefined) sum2 += '有效 IP: ' + data.valid_ip_count + '，';
      if (data.mode) sum2 += '模式: ' + data.mode + '，';
      if (data.stats && data.stats.merge_ratio !== undefined) sum2 += '合并比: ' + data.stats.merge_ratio + '，';
      if (data.stats && data.stats.rule_limit_exceeded) sum2 += '规则数超限，';
      sum2 += 'CIDR 数: ' + data.cidrs.length + '</div>';
      var tbl2 = '<div class="table-wrap"><table>' + arrToRows(data.cidrs, 'cidrs') + '</table></div>';
      if (data.formats && Object.keys(data.formats).length > 0) {
        sum2 += '<div class="result-summary" style="margin-top:0.75rem">平台格式</div>';
        for (var fmt in data.formats) {
          if (data.formats.hasOwnProperty(fmt)) {
            sum2 += '<div class="result-summary">' + escapeHtml(fmt) + '</div>';
            tbl2 += '<div class="table-wrap"><table><thead><tr><th>格式内容</th></tr></thead><tbody><tr><td style="white-space:pre-wrap">' + escapeHtml(data.formats[fmt]) + '</td></tr></tbody></table></div>';
          }
        }
      }
      return pair(sum2, tbl2);
    }

    if (data.ips && Array.isArray(data.ips)) {
      var sum3 = '<div class="result-summary">';
      if (data.cidr_count !== undefined) sum3 += 'CIDR 数: ' + data.cidr_count + '，';
      sum3 += 'IP 数: ' + (data.ip_count !== undefined ? data.ip_count : data.ips.length) + '</div>';
      return pair(sum3, '<div class="table-wrap"><table>' + arrToRows(data.ips, 'ips') + '</table></div>');
    }

    if (data.input_cidr_count !== undefined && data.cidrs) {
      return pair('<div class="result-summary">输入 CIDR: ' + data.input_cidr_count + '，输出: ' + (data.output_cidr_count || data.cidrs.length) + '，合并比: ' + (data.merge_ratio != null ? data.merge_ratio : '') + '</div>', '<div class="table-wrap"><table>' + arrToRows(data.cidrs, 'cidrs') + '</table></div>');
    }

    if (data.op !== undefined && (data.ips || data.cidrs)) {
      var sum4 = '<div class="result-summary">运算: ' + data.op + '，';
      if (data.ip_count !== undefined) sum4 += 'IP 数: ' + data.ip_count + '，';
      if (data.cidr_count !== undefined) sum4 += 'CIDR 数: ' + data.cidr_count + '</div>';
      var tbl4 = '';
      if (data.ips && data.ips.length) {
        sum4 += '<div class="result-summary">IP 列表</div>';
        tbl4 += '<div class="table-wrap"><table>' + arrToRows(data.ips, 'ips') + '</table></div>';
      }
      if (data.cidrs && data.cidrs.length) {
        sum4 += '<div class="result-summary">CIDR 列表</div>';
        tbl4 += '<div class="table-wrap"><table>' + arrToRows(data.cidrs, 'cidrs') + '</table></div>';
      }
      return pair(sum4, tbl4);
    }

    if (data.input_count !== undefined && (data.ips || data.cidrs)) {
      var sum5 = '<div class="result-summary">输入: ' + data.input_count + '，匹配: ' + (data.matched_count || '') + '，输出: ' + (data.output_count || '') + '</div>';
      var tbl5 = '';
      if (data.ips && data.ips.length) tbl5 += '<div class="table-wrap"><table>' + arrToRows(data.ips, 'ips') + '</table></div>';
      if (data.cidrs && data.cidrs.length) tbl5 += '<div class="table-wrap"><table>' + arrToRows(data.cidrs, 'cidrs') + '</table></div>';
      return pair(sum5, tbl5);
    }

    if ((data.ips || data.cidrs) && (data.ip_count !== undefined || data.cidr_count !== undefined)) {
      var sum6 = '<div class="result-summary">IP 数: ' + (data.ip_count || 0) + '，CIDR 数: ' + (data.cidr_count || 0) + '</div><div class="result-summary">CIDR</div><div class="result-summary">IP</div>';
      var tbl6 = '';
      if (data.cidrs && data.cidrs.length) tbl6 += '<div class="table-wrap"><table>' + arrToRows(data.cidrs, 'cidrs') + '</table></div>';
      if (data.ips && data.ips.length) tbl6 += '<div class="table-wrap"><table>' + arrToRows(data.ips, 'ips') + '</table></div>';
      return pair(sum6, tbl6);
    }

    if (data.results && Array.isArray(data.results) && data.results.length > 0) {
      var sum7 = '<div class="result-summary">共 ' + data.results.length + ' 条</div>';
      if (data.count !== undefined) sum7 += '<div class="result-summary" style="margin-top:0.5rem">count: ' + data.count + '</div>';
      return pair(sum7, '<div class="table-wrap"><table>' + objArrToTable(data.results) + '</table></div>');
    }

    return pair('', '<div class="table-wrap"><table>' + keyValueTable(data) + '</table></div>');
  };
})();
