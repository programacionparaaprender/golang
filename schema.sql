IF DB_ID(N'ProductDB') IS NULL
BEGIN
    CREATE DATABASE ProductDB;
END;
GO

USE ProductDB;
GO

IF OBJECT_ID(N'dbo.Products', N'U') IS NULL
BEGIN
    CREATE TABLE dbo.Products (
        Id INT IDENTITY(1,1) NOT NULL PRIMARY KEY,
        Name NVARCHAR(200) NOT NULL,
        Description NVARCHAR(MAX) NOT NULL DEFAULT N'',
        Price DECIMAL(18,2) NOT NULL,
        Stock INT NOT NULL,
        CONSTRAINT CK_Products_Price_NonNegative CHECK (Price >= 0),
        CONSTRAINT CK_Products_Stock_NonNegative CHECK (Stock >= 0)
    );
END;
GO
