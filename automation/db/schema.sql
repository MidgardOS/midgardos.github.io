--
-- File generated with SQLiteStudio v3.4.4 on Sun Dec 27 23:27:24 2026
--
-- Text encoding used: UTF-8
--
PRAGMA foreign_keys = off;
BEGIN TRANSACTION;

-- Table: Licenses
DROP TABLE IF EXISTS Licenses;

CREATE TABLE IF NOT EXISTS Licenses (
    Id          INTEGER PRIMARY KEY AUTOINCREMENT
                        UNIQUE
                        NOT NULL,
    LicenseName STRING  UNIQUE
                        NOT NULL
);

INSERT INTO Licenses (
                         Id,
                         LicenseName
                     )
                     VALUES (
                         1,
                         'NONE'
                     );


-- Table: PkgDependencies
DROP TABLE IF EXISTS PkgDependencies;

CREATE TABLE IF NOT EXISTS PkgDependencies (
    Id            INTEGER PRIMARY KEY AUTOINCREMENT
                          UNIQUE
                          NOT NULL,
    PkgId         INTEGER REFERENCES Pkgs (Id) 
                          NOT NULL,
    PkgDependency INTEGER REFERENCES Pkgs (Id) 
                          NOT NULL
                          DEFAULT (1) 
);


-- Table: Pkgs
DROP TABLE IF EXISTS Pkgs;

CREATE TABLE IF NOT EXISTS Pkgs (
    Id                                   INTEGER PRIMARY KEY AUTOINCREMENT
                                                 UNIQUE
                                                 NOT NULL,
    PkgName                              STRING  NOT NULL,
    PkgVersion                           STRING  NOT NULL,
    PkgBuildNumber                       INTEGER NOT NULL,
    PkgLicense                           INTEGER REFERENCES Licenses (Id) 
                                                 NOT NULL,
    PkgSummary                           STRING  NOT NULL,
    PkgDescription                       TEXT    NOT NULL,
    PkgType                              INTEGER REFERENCES PkgTypes (Id) 
                                                 NOT NULL,
    PkgState                             INTEGER REFERENCES States (Id) 
                                                 NOT NULL
                                                 DEFAULT (1),
    PkgInstallStage                      INTEGER REFERENCES Stages (Id) 
                                                 NOT NULL,
    PkgPreScriptletInterpreter           STRING  DEFAULT [/bin/bash]
                                                 NOT NULL,
    PkgPreRunElevated                    BOOLEAN DEFAULT (FALSE) 
                                                 NOT NULL,
    PkgPreScriptlet                      STRING,
    PkgPatchingScriptletInterpreter      STRING  DEFAULT [/bin/bash]
                                                 NOT NULL,
    PkgPatchingRunElevated               BOOLEAN NOT NULL
                                                 DEFAULT (FALSE),
    PkgPatchingScriptlet                 STRING,
    PkgConfigurationScriptletInterpreter STRING  NOT NULL
                                                 DEFAULT [/bin/bash],
    PkgConfigurationRunElevated          BOOLEAN NOT NULL
                                                 DEFAULT (FALSE),
    PkgConfigurationScriptlet            STRING,
    PkgCompilationScriptletInterpreter   STRING  NOT NULL
                                                 DEFAULT [/bin/bash],
    PkgCompilationRunElevated            BOOLEAN NOT NULL
                                                 DEFAULT (FALSE),
    PkgCompilationScriptlet              STRING,
    PkgTestScriptletInterpreter          STRING  NOT NULL
                                                 DEFAULT [/bin/bash],
    PkgTestRunElevated                   BOOLEAN NOT NULL
                                                 DEFAULT (FALSE),
    PkgTestScriptlet                     STRING,
    PkgInstallScriptletInterpreter       STRING  NOT NULL
                                                 DEFAULT [/bin/bash],
    PkgInstallRunElevated                BOOLEAN NOT NULL
                                                 DEFAULT (FALSE),
    PkgInstallScriptlet                  STRING,
    PkgPostInstallScriptletInterpreter   STRING  NOT NULL
                                                 DEFAULT [/bin/bash],
    PkgPostInstallRunElevated            BOOLEAN NOT NULL
                                                 DEFAULT (FALSE),
    PkgPostInstallScriptlet              STRING
);

INSERT INTO Pkgs (
                     Id,
                     PkgName,
                     PkgVersion,
                     PkgBuildNumber,
                     PkgLicense,
                     PkgSummary,
                     PkgDescription,
                     PkgType,
                     PkgState,
                     PkgInstallStage,
                     PkgPreScriptletInterpreter,
                     PkgPreRunElevated,
                     PkgPreScriptlet,
                     PkgPatchingScriptletInterpreter,
                     PkgPatchingRunElevated,
                     PkgPatchingScriptlet,
                     PkgConfigurationScriptletInterpreter,
                     PkgConfigurationRunElevated,
                     PkgConfigurationScriptlet,
                     PkgCompilationScriptletInterpreter,
                     PkgCompilationRunElevated,
                     PkgCompilationScriptlet,
                     PkgTestScriptletInterpreter,
                     PkgTestRunElevated,
                     PkgTestScriptlet,
                     PkgInstallScriptletInterpreter,
                     PkgInstallRunElevated,
                     PkgInstallScriptlet,
                     PkgPostInstallScriptletInterpreter,
                     PkgPostInstallRunElevated,
                     PkgPostInstallScriptlet
                 )
                 VALUES (
                     1,
                     'NONE',
                     0,
                     0,
                     1,
                     'NONE',
                     'NONE',
                     1,
                     9,
                     1,
                     '/bin/bash',
                     0,
                     NULL,
                     '/bin/bash',
                     0,
                     NULL,
                     '/bin/bash',
                     0,
                     NULL,
                     '/bin/bash',
                     0,
                     NULL,
                     '/bin/bash',
                     0,
                     NULL,
                     '/bin/bash',
                     0,
                     NULL,
                     '/bin/bash',
                     0,
                     NULL
                 );


-- Table: PkgSources
DROP TABLE IF EXISTS PkgSources;

CREATE TABLE IF NOT EXISTS PkgSources (
    Id               INTEGER PRIMARY KEY AUTOINCREMENT
                             UNIQUE
                             NOT NULL,
    PkgId            INTEGER REFERENCES Pkgs (Id) 
                             NOT NULL,
    PkgPrimarySource BOOLEAN NOT NULL,
    PkgSrcUrl        STRING  NOT NULL
);


-- Table: PkgTypes
DROP TABLE IF EXISTS PkgTypes;

CREATE TABLE IF NOT EXISTS PkgTypes (
    Id                 INTEGER PRIMARY KEY AUTOINCREMENT
                               UNIQUE
                               NOT NULL,
    PkgTypeName        STRING  UNIQUE
                               NOT NULL,
    PkgTypeDescription STRING  NOT NULL
);

INSERT INTO PkgTypes (
                         Id,
                         PkgTypeName,
                         PkgTypeDescription
                     )
                     VALUES (
                         1,
                         'SrcBuild',
                         'Packages that are built from source code and are not binary packaged'
                     );

INSERT INTO PkgTypes (
                         Id,
                         PkgTypeName,
                         PkgTypeDescription
                     )
                     VALUES (
                         2,
                         'RpmPkg',
                         'Packages that are built as binary RPMs'
                     );


-- Table: Stages
DROP TABLE IF EXISTS Stages;

CREATE TABLE IF NOT EXISTS Stages (
    Id               INTEGER PRIMARY KEY AUTOINCREMENT
                             UNIQUE
                             NOT NULL,
    StageName        STRING  UNIQUE
                             NOT NULL,
    StageDescription TEXT    NOT NULL
);

INSERT INTO Stages (
                       Id,
                       StageName,
                       StageDescription
                   )
                   VALUES (
                       1,
                       'HostPrep',
                       'Preparation of the build host OS'
                   );

INSERT INTO Stages (
                       Id,
                       StageName,
                       StageDescription
                   )
                   VALUES (
                       2,
                       'CrossCompilerBuild',
                       'Build of the cross-compiler toolchain'
                   );

INSERT INTO Stages (
                       Id,
                       StageName,
                       StageDescription
                   )
                   VALUES (
                       3,
                       'TemporaryToolsBuild',
                       'Build of temporary tools for use later in the build process'
                   );

INSERT INTO Stages (
                       Id,
                       StageName,
                       StageDescription
                   )
                   VALUES (
                       4,
                       'ChangeRootToolsBuild',
                       'Build of  initial host-isolated software inside a chroot'
                   );

INSERT INTO Stages (
                       Id,
                       StageName,
                       StageDescription
                   )
                   VALUES (
                       5,
                       'BasicSystemBuild',
                       'Build of the base components of the operating system as source-built components'
                   );

INSERT INTO Stages (
                       Id,
                       StageName,
                       StageDescription
                   )
                   VALUES (
                       6,
                       'RpmPkgBuild',
                       'Build of RPM packages for the operating system'
                   );


-- Table: States
DROP TABLE IF EXISTS States;

CREATE TABLE IF NOT EXISTS States (
    Id        INTEGER PRIMARY KEY AUTOINCREMENT
                      UNIQUE
                      NOT NULL,
    StateName STRING  UNIQUE
                      NOT NULL
);

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       1,
                       'NotInstalled'
                   );

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       2,
                       'PrePrepare'
                   );

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       3,
                       'Patching'
                   );

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       4,
                       'Configuring'
                   );

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       5,
                       'Compiling'
                   );

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       6,
                       'Testing'
                   );

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       7,
                       'Installing'
                   );

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       8,
                       'PostInstall'
                   );

INSERT INTO States (
                       Id,
                       StateName
                   )
                   VALUES (
                       9,
                       'Installed'
                   );


COMMIT TRANSACTION;
PRAGMA foreign_keys = on;
