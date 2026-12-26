//
// Linux
//
// fpc -opib.exe pib.pas
//
// Windows 
//
// fpc pib.pas
//

program pib;

{$mode objfpc}{$H+}

{$IFDEF WINDOWS} 
uses Classes, SysUtils, fphttp, httpdefs, fpfcgi, httproute, fpJson, jsonparser, Math;
{$ELSE}
{$IFDEF LINUX}
uses Classes, SysUtils, fphttp, httpdefs, fpfcgi, httproute, fpJson, jsonparser, Math;
{$ELSE}
uses Classes, SysUtils, fphttp, httpdefs, fpfcgi, httproute, fpJson, jsonparser, Math;
{$ENDIF}
{$ENDIF}
  
type
  TItemJSON = record
    D2C: Integer;
    D2N: string;
    D3C: Integer;
    D3N: string;
    V: double;
  end;

var
  Items: array of TItemJSON;

function GetXAxisSequence(D2C: Integer): string;
var
  I: Integer;
  Values: string;
  SB: TStringBuilder; 
begin
  SB := TStringBuilder.Create;
  try
    for I := Low(Items) to High(Items) do
    begin
      if CompareValue(Items[I].D2C, D2C) = 0 then
      begin
        SB.Append('"');
        SB.Append((Items[I].D3N));
        SB.Append('"');
        SB.Append(',');
      end; 
    end;
    Values := SB.ToString;
    if (Length(Values) > 0) and (Values[Length(Values)] = ',') then SetLength(Values, Length(Values) - 1);
    Result := Values;
  finally
    SB.Free;
  end;   
end;

function GetYAxisSequence(D2C: Integer): string;
var
  I: Integer;
  Values: string;
  SB: TStringBuilder; 
begin
  SB := TStringBuilder.Create;
  try
    for I := Low(Items) to High(Items) do
    begin
      if CompareValue(Items[I].D2C, D2C) = 0 then
      begin
        SB.Append((Items[I].V));
        SB.Append(',');
      end; 
    end;
    Values := SB.ToString;
    if (Length(Values) > 0) and (Values[Length(Values)] = ',') then SetLength(Values, Length(Values) - 1);
    Result := Values;
  finally
    SB.Free;
  end;   
end;

function MainHTML(Title, XAxisSequence, YAxisSequence, BC, BGC: string): string;
var
  SB: TStringBuilder;
begin
  SB := TStringBuilder.Create;
  try
    SB.Append('<!DOCTYPE html>');
    SB.Append('<html lang="en-US">');
    SB.Append('<head>');
    SB.Append('<meta charset="utf-8">');
    SB.Append('<meta name="viewport" content="width=device-width, initial-scale=1">');
    SB.Append('<link rel="icon" type="image/x-icon" href="/aid/images/favicon.ico">');
    SB.Append('<link href="/aid/chart/chart.min.css" rel="stylesheet">');
    SB.Append('<script src="/aid/chart/chart.min.js"></script>');
    SB.Append('<link href="/aid/styles/general.css" rel="stylesheet">');
    SB.Append('<title>PIB Brasil</title>');
    SB.Append('</head>');
    SB.Append('<body>');
    SB.Append('<h3>PIB Brasil (IBGE)</h3>');
    SB.Append('<form id="mainForm" name="mainForm" method="POST">');
    SB.Append('<input id="submit1" name="submit1" type="submit" value="Agropecuária" formaction="/agriculture-and-livestock">');
    SB.Append('<input id="submit2" name="submit2" type="submit" value="Comércio" formaction="/commerce">');
    SB.Append('<input id="submit3" name="submit3" type="submit" value="Construção" formaction="/construction">');    
    SB.Append('<input id="submit4" name="submit4" type="submit" value="Indústria" formaction="/industry">');
    SB.Append('<input id="submit5" name="submit5" type="submit" value="Serviços" formaction="/services">');
    SB.Append('</form>');
    SB.Append('<br>');    
    SB.Append('<canvas id="chart" name="chart"></canvas>');
    SB.Append('<script type="text/javascript">');
    SB.Append('var xValues = [], yValues = [];');
    SB.Append('xValues.push(');
    SB.AppendFormat('%s', [XAxisSequence]);
    SB.Append(');');
    SB.Append('yValues.push(');
    SB.AppendFormat('%s', [YAxisSequence]);
    SB.Append(');');
    SB.Append('new Chart("chart", {');
    SB.Append('type: "bar",');
    SB.Append('data: {');
    SB.Append('labels: xValues,');
    SB.AppendFormat('datasets: [{label: "Índice", borderWidth: 2, borderColor: "%s", backgroundColor: "%s", data: yValues}]', [BC, BGC]);
    SB.Append('},');
    SB.Append('options: {legend: {display: false},');
    SB.AppendFormat('title: {display: true, text: "%s"}', [Title]);
    SB.Append('},');
    SB.Append('responsive: true');
    SB.Append('});');    
    SB.Append('</script>');
    SB.Append('</body>');	
    SB.Append('</html>');
    Result := SB.ToString;
  finally
    SB.Free;
  end;
end;

procedure AgricultureAndLivestockHandler(ARequest: TRequest; AResponse: TResponse);
const
  D2C = 90687;
  D2N = 'Agropecuária';
  BC = '#00800070';
  BGC = '#00B30070';
  ContentType = 'text/html; charset=UTF-8';
var
  XAxisSequence, YAxisSequence : string;
begin
  XAxisSequence := GetXAxisSequence(D2C);
  YAxisSequence := GetYAxisSequence(D2C);
  AResponse.ContentType := ContentType;
  AResponse.Content := MainHTML(D2N, XAxisSequence, YAxisSequence, BC, BGC);
end;

procedure CommerceHandler(ARequest: TRequest; AResponse: TResponse);
const
  D2C = 90697;
  D2N = 'Comércio';
  BC = '#FF000070';
  BGC = '#FF660070';
  ContentType = 'text/html; charset=UTF-8';
var
  XAxisSequence, YAxisSequence : string;
begin
  XAxisSequence := GetXAxisSequence(D2C);
  YAxisSequence := GetYAxisSequence(D2C);
  AResponse.ContentType := ContentType;
  AResponse.Content := MainHTML(D2N, XAxisSequence, YAxisSequence, BC, BGC);
end;

procedure ConstructionHandler(ARequest: TRequest; AResponse: TResponse);
const
  D2C = 90694;
  D2N = 'Construção';
  BC = '#3361FF70';
  BGC = '#33C7FF70';
  ContentType = 'text/html; charset=UTF-8';
var
  XAxisSequence, YAxisSequence : string;
begin
  XAxisSequence := GetXAxisSequence(D2C);
  YAxisSequence := GetYAxisSequence(D2C);
  AResponse.ContentType := ContentType;
  AResponse.Content := MainHTML(D2N, XAxisSequence, YAxisSequence, BC, BGC);
end;

procedure IndexHandler(ARequest: TRequest; AResponse: TResponse);
begin
  AResponse.ContentType := 'text/html; charset=UTF-8';
  AResponse.Content := MainHTML('', '', '', '', '');
end;

procedure IndustryHandler(ARequest: TRequest; AResponse: TResponse);
const
  D2C = 90691;
  D2N = 'Indústria';
  BC = '#00337F70';
  BGC = '#1469B270';
  ContentType = 'text/html; charset=UTF-8';
var
  XAxisSequence, YAxisSequence : string;
begin
  XAxisSequence := GetXAxisSequence(D2C);
  YAxisSequence := GetYAxisSequence(D2C);
  AResponse.ContentType := ContentType;
  AResponse.Content := MainHTML(D2N, XAxisSequence, YAxisSequence, BC, BGC);
end;

procedure LoadData();
var
  FS: TFileStream;
  RootData: TJSONData;
  AY: TJSONArray;
  JO: TJSONObject;
  Item: TItemJson;
  I: Integer;
  FilePath: string;
begin
  FilePath := IncludeTrailingPathDelimiter(ExtractFilePath(ParamStr(0))) + 'pib.json';
  FS := TFileStream.Create(FilePath, fmOpenRead or fmShareDenyWrite);
  try
    FS.Position := 0;
    RootData := GetJSON(FS, True);
    try
      AY := TJSONArray(RootData);
      SetLength(Items, AY.Count);
      for I := 0 to AY.Count - 1 do
      begin
        JO := AY.Objects[I];
        Item.D2C := JO.Integers['D2C'];
        Item.D2N := JO.Strings['D2N'];
        Item.D3C := JO.Integers['D3C'];
        Item.D3N := JO.Strings['D3N'];
        Item.V := JO.Floats['V'];
        Items[i] := Item;
      end;
    finally
      RootData.Free;
    end;
  finally
    FS.Free;
  end; 
end;

procedure ServicesHandler(ARequest: TRequest; AResponse: TResponse);
const
  D2C = 90696;
  D2N = 'Serviços';
  BC = '#c0c0c070';
  BGC = '#ffff0ef3';
  ContentType = 'text/html; charset=UTF-8';
var
  XAxisSequence, YAxisSequence : string;
begin
  XAxisSequence := GetXAxisSequence(D2C);
  YAxisSequence := GetYAxisSequence(D2C);
  AResponse.ContentType := ContentType;
  AResponse.Content := MainHTML(D2N, XAxisSequence, YAxisSequence, BC, BGC);
end;

begin
  DefaultFormatSettings.DecimalSeparator := '.';
  LoadData;
  HTTPRouter.RegisterRoute('/agriculture-and-livestock', rmPost, @AgricultureAndLivestockHandler, False);
  HTTPRouter.RegisterRoute('/commerce', rmPost, @CommerceHandler, False);
  HTTPRouter.RegisterRoute('/construction', rmPost, @ConstructionHandler, False);
  HTTPRouter.RegisterRoute('/industry', rmPost, @IndustryHandler, False);
  HTTPRouter.RegisterRoute('/services', rmPost, @ServicesHandler, False);
  HTTPRouter.RegisterRoute('/', rmAll, @IndexHandler, True);  
  Application.Port := 9010;
  Application.Initialize;
  Application.Run;
end.
