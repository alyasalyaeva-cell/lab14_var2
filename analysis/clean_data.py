import polars as pl
from import_data import load_weather_data

def clean_data(df):
    print("=== Step 1: Remove duplicates ===")
    before = df.height
    df = df.unique()
    after = df.height
    print(f"Removed {before - after} duplicates")

    print("\n=== Step 2: Handle missing values ===")
    print(f"Nulls before: {df.null_count()}")
    df = df.drop_nulls()
    print(f"Rows after dropping nulls: {df.height}")

    print("\n=== Step 3: Filter invalid temperatures ===")
    before = df.height
    df = df.filter(
        (pl.col("temp") > -50) & (pl.col("temp") < 60)
    )
    print(f"Removed {before - df.height} rows with invalid temp")

    print("\n=== Step 4: Ensure correct types ===")
    df = df.with_columns([
        pl.col("humidity").cast(pl.Int64),
        pl.col("pressure").cast(pl.Int64),
    ])

    return df

if __name__ == "__main__":
    raw = load_weather_data()
    if raw is not None:
        cleaned = clean_data(raw)
        print("\n=== Cleaned data ===")
        print(cleaned.head())
        print(f"\nFinal shape: {cleaned.height} rows x {cleaned.width} cols")
