import polars as pl
from import_data import load_weather_data
from clean_data import clean_data

def save_to_parquet(df, path="../data/weather_clean.parquet"):
    df.write_parquet(path, compression="zstd")
    print(f"Saved {df.height} rows to {path}")

if __name__ == "__main__":
    raw = load_weather_data()
    if raw is not None:
        cleaned = clean_data(raw)
        save_to_parquet(cleaned)
