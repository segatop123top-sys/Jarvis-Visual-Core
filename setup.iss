[Setup]
AppId=JarvisAgentBeta
AppName=JARVIS Agent (Beta)
AppVersion=1.2.0-beta
VersionInfoVersion=1.2.0.0
DefaultDirName={localappdata}\Programs\JARVIS Agent
DefaultGroupName=JARVIS Agent (Beta)
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
UninstallDisplayIcon={app}\Jarvis.exe
SetupIconFile=assets\jarvis.ico
OutputDir=out
OutputBaseFilename=Jarvis-Agent-Setup-1.2.0-beta-x64
WizardStyle=modern
Compression=lzma2
SolidCompression=yes
DisableProgramGroupPage=yes
DisableDirPage=no
DisableReadyPage=no
UsePreviousSetupType=no
UsePreviousTasks=no
CloseApplications=no
RestartApplications=no
AllowNoIcons=yes
InfoBeforeFile=INSTALL.txt

[Languages]
Name: "ru"; MessagesFile: "compiler:Languages\Russian.isl"

[Types]
Name: "quick"; Description: "Qwen 3.5 4B  ·  быстрее, загрузка модели 3,3 ГБ"
Name: "quality"; Description: "Qwen 3.5 9B  ·  для кода, загрузка модели 6,6 ГБ"
Name: "only"; Description: "Только приложение  ·  без загрузки моделей"

[Components]
Name: "core"; Description: "JARVIS Agent (Beta), README и инструкция"; Types: quick quality only; Flags: fixed
Name: "lite"; Description: "Локальная Qwen 3.5 4B"; Types: quick; Flags: fixed
Name: "full"; Description: "Локальная Qwen 3.5 9B"; Types: quality; Flags: fixed

[Tasks]
Name: "desktopicon"; Description: "Создать ярлык на рабочем столе"; Flags: checkedonce

[Files]
Source: "out\Jarvis.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "INSTALL.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "AGENT-DEV.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "third_party\OpenUltron\LICENSE"; DestDir: "{app}\licenses\OpenUltron"
Source: "third_party\OpenUltron\NOTICE"; DestDir: "{app}\licenses\OpenUltron"

[Icons]
Name: "{group}\JARVIS Agent (Beta)"; Filename: "{app}\Jarvis.exe"
Name: "{group}\Инструкция"; Filename: "{app}\INSTALL.txt"
Name: "{group}\README и лицензии"; Filename: "{app}\README.md"
Name: "{userdesktop}\J.A.R.V.I.S. Агент (Beta)"; Filename: "{app}\Jarvis.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\Jarvis.exe"; Description: "Запустить JARVIS Agent (Beta)"; Flags: nowait postinstall skipifsilent
Filename: "{app}\INSTALL.txt"; Description: "Открыть инструкцию"; Flags: postinstall shellexec skipifsilent unchecked

[Code]
var
  DownloadPage: TDownloadWizardPage;

function SetEnvironmentVariable(Name, Value: String): Boolean;
  external 'SetEnvironmentVariableW@kernel32.dll stdcall';

procedure InitializeWizard;
begin
  DownloadPage := CreateDownloadPage('Установка Ollama', 'Скачивание и проверка дистрибутива', nil);
  DownloadPage.ShowBaseNameInsteadOfUrl := True;
end;

function OllamaPath: String;
begin
  Result := ExpandConstant('{localappdata}\Programs\Ollama\ollama.exe');
  if FileExists(Result) then exit;
  Result := ExpandConstant('{pf64}\Ollama\ollama.exe');
  if FileExists(Result) then exit;
  Result := FileSearch('ollama.exe', GetEnv('PATH'));
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Model, Ollama, Jarvis: String;
  Code: Integer;
begin
  Result := '';
  if WizardSetupType(False) = 'only' then begin
    try
      ExtractTemporaryFile('Jarvis.exe');
      Jarvis := ExpandConstant('{tmp}\Jarvis.exe');
      if not Exec(Jarvis, '-configure-agent', '', SW_HIDE, ewWaitUntilTerminated, Code) or (Code <> 0) then
        Result := 'Не удалось записать заводские настройки агента. Проверьте доступ к папке профиля.';
    except
      Result := GetExceptionMessage;
    end;
    exit;
  end;
  if WizardSetupType(False) = 'quality' then
    Model := 'qwen3.5:9b'
  else
    Model := 'qwen3.5:4b';
  try
    Ollama := OllamaPath;
    if Ollama = '' then begin
      DownloadPage.Clear;
      DownloadPage.Add('https://github.com/ollama/ollama/releases/download/v0.40.26/OllamaSetup.exe',
        'OllamaSetup.exe', 'c9863bd8abebee1edc956b10513ee80e553e8a9e23c23b3b2ba342e9d4ffcd66');
      DownloadPage.Show;
      try
        DownloadPage.Download;
      finally
        DownloadPage.Hide;
      end;
      if not Exec(ExpandConstant('{tmp}\OllamaSetup.exe'), '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP-', '',
        SW_HIDE, ewWaitUntilTerminated, Code) or (Code <> 0) then begin
        Result := 'Не удалось установить Ollama. Установите её с ollama.com/download/windows и повторите попытку.';
        exit;
      end;
      Ollama := OllamaPath;
      if Ollama = '' then begin
        Result := 'Ollama не найдена после установки. Перезапустите установщик.';
        exit;
      end;
    end;
    SetEnvironmentVariable('OLLAMA_HOST', '127.0.0.1:11434');
    SetEnvironmentVariable('PATH', ExtractFileDir(Ollama) + ';' + GetEnv('PATH'));
    ExtractTemporaryFile('Jarvis.exe');
    Jarvis := ExpandConstant('{tmp}\Jarvis.exe');
    if not Exec(Jarvis, '-prepare-model=' + Model, '', SW_HIDE, ewWaitUntilTerminated, Code) then begin
      Result := 'Не удалось запустить проверку модели.';
      exit;
    end;
    if Code = 3 then begin
      Log('Downloading ' + Model);
      WizardForm.PreparingLabel.Caption := 'Загрузка ' + Model + '. Дождитесь завершения загрузки в окне Ollama.';
      if not Exec(Ollama, 'pull ' + Model, '', SW_SHOWNORMAL, ewWaitUntilTerminated, Code) or (Code <> 0) then begin
        Result := 'Не удалось скачать модель. Проверьте интернет и место на диске, затем повторите попытку.';
        exit;
      end;
      if not Exec(Jarvis, '-prepare-model=' + Model, '', SW_HIDE, ewWaitUntilTerminated, Code) then Code := 2;
    end;
    Log('Local model verification ' + Model + ' returned ' + IntToStr(Code));
    if Code = 4 then Result := 'Не удалось записать настройки. Проверьте доступ к папке профиля.'
    else if Code <> 0 then Result := 'Ollama не подтвердила наличие модели. Обновите Ollama и повторите попытку.';
  except
    Result := GetExceptionMessage;
  end;
end;
